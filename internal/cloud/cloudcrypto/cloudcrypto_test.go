package cloudcrypto

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func newTestSealer(t *testing.T) *Sealer {
	t.Helper()
	key := make([]byte, KeySize)
	for i := range key {
		key[i] = byte(i)
	}
	s, err := NewSealer(key)
	if err != nil {
		t.Fatalf("new sealer: %v", err)
	}
	return s
}

func TestSealStringRoundTrip(t *testing.T) {
	s := newTestSealer(t)
	for _, plain := range []string{
		"hello",
		"反向代理配置在 nginx.conf 里",
		strings.Repeat("x", 5000),
		"line1\nline2\t\"quoted\"",
	} {
		sealed, err := s.SealString(plain)
		if err != nil {
			t.Fatalf("seal %q: %v", plain[:min(len(plain), 20)], err)
		}
		if !IsSealed(sealed) {
			t.Fatalf("sealed value missing marker: %q", sealed[:min(len(sealed), 20)])
		}
		if strings.Contains(sealed, plain) {
			t.Fatalf("plaintext visible in envelope")
		}
		back, err := s.OpenString(sealed)
		if err != nil {
			t.Fatalf("open: %v", err)
		}
		if back != plain {
			t.Fatalf("round trip mismatch")
		}
	}
}

func TestSealStringIsDeterministic(t *testing.T) {
	s := newTestSealer(t)
	a, _ := s.SealString("same input")
	b, _ := s.SealString("same input")
	// Chunk ids are the hash of the sealed payload and the server validates
	// them, so re-sealing identical content must reproduce identical bytes.
	// A random nonce here would mint a new chunk id on every retry and defeat
	// content-addressed dedup.
	if a != b {
		t.Fatal("re-sealing the same plaintext produced different envelopes")
	}
	c, _ := s.SealString("different input")
	if a == c {
		t.Fatal("different plaintexts produced the same envelope")
	}
}

func TestEmptyAndAlreadySealedPassThrough(t *testing.T) {
	s := newTestSealer(t)
	if out, _ := s.SealString(""); out != "" {
		t.Fatalf("empty string was sealed: %q", out)
	}
	once, _ := s.SealString("payload")
	twice, _ := s.SealString(once)
	// A retry after a partial push must not nest envelopes -- that would need
	// two Opens to recover and silently corrupt anything expecting one.
	if twice != once {
		t.Fatal("re-sealing an envelope produced a nested one")
	}
}

func TestOpenPassesThroughPlaintext(t *testing.T) {
	s := newTestSealer(t)
	// Rows written before encryption was enabled, or pulled from a server that
	// still holds plaintext, must survive Open untouched.
	out, err := s.OpenString("not encrypted at all")
	if err != nil {
		t.Fatalf("open plaintext: %v", err)
	}
	if out != "not encrypted at all" {
		t.Fatalf("plaintext was altered: %q", out)
	}
}

func TestOpenRejectsWrongKeyAndTampering(t *testing.T) {
	s := newTestSealer(t)
	sealed, _ := s.SealString("secret content")

	other := make([]byte, KeySize)
	for i := range other {
		other[i] = byte(255 - i)
	}
	wrong, err := NewSealer(other)
	if err != nil {
		t.Fatalf("new sealer: %v", err)
	}
	if _, err := wrong.OpenString(sealed); err == nil {
		t.Fatal("opening with the wrong key succeeded")
	}

	// Flip a byte in the ciphertext. GCM authenticates, so this must fail
	// loudly rather than yield garbage that would be written into the store.
	body := []byte(strings.TrimPrefix(sealed, "enc:v1:"))
	body[len(body)-1] ^= 0x01
	if _, err := s.OpenString("enc:v1:" + string(body)); err == nil {
		t.Fatal("opening tampered ciphertext succeeded")
	}
}

func TestSealMutationPayloadOnlyTouchesContentFields(t *testing.T) {
	s := newTestSealer(t)
	orig := []byte(`{"sync_id":"obs-1","session_id":"s1","project":"engram","type":"discovery","scope":"project","topic_key":"architecture/auth","revision_count":3,"title":"标题","content":"正文","last_seen_at":null}`)

	sealed, err := s.SealMutationPayload("observation", orig)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(sealed, &got); err != nil {
		t.Fatalf("sealed payload is not valid JSON: %v", err)
	}
	// The server validates and indexes on these; they must stay readable or
	// push is rejected.
	for field, want := range map[string]any{
		"sync_id":    "obs-1",
		"session_id": "s1",
		"project":    "engram",
		"type":       "discovery",
		"scope":      "project",
		"topic_key":  "architecture/auth",
	} {
		if got[field] != want {
			t.Fatalf("%s = %v, want %v", field, got[field], want)
		}
	}
	if got["revision_count"] != float64(3) {
		t.Fatalf("revision_count = %v, want 3", got["revision_count"])
	}
	if got["last_seen_at"] != nil {
		t.Fatalf("null field was altered: %v", got["last_seen_at"])
	}
	for _, f := range []string{"title", "content"} {
		v, _ := got[f].(string)
		if !IsSealed(v) {
			t.Fatalf("%s was not sealed: %q", f, v)
		}
	}
	if strings.Contains(string(sealed), "正文") {
		t.Fatal("plaintext content still present in payload")
	}

	opened, err := s.OpenMutationPayload("observation", sealed)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	var back map[string]any
	if err := json.Unmarshal(opened, &back); err != nil {
		t.Fatalf("opened payload invalid: %v", err)
	}
	if back["title"] != "标题" || back["content"] != "正文" {
		t.Fatalf("round trip lost content: %v / %v", back["title"], back["content"])
	}
}

func TestSealMutationPayloadUnknownEntityUntouched(t *testing.T) {
	s := newTestSealer(t)
	orig := []byte(`{"sync_id":"rel-1","source_id":"a","target_id":"b"}`)
	out, err := s.SealMutationPayload("relation", orig)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if string(out) != string(orig) {
		t.Fatalf("relation payload was modified: %s", out)
	}
}

func TestSealChunkRoundTrip(t *testing.T) {
	s := newTestSealer(t)
	orig := []byte(`{"sessions":[{"id":"s1","project":"engram","directory":"/tmp","summary":"会话摘要"}],"observations":[{"sync_id":"o1","title":"标题","content":"正文","project":"engram"}],"prompts":[{"sync_id":"p1","content":"用户提问","session_id":"s1"}]}`)

	sealed, err := s.SealChunk(orig)
	if err != nil {
		t.Fatalf("seal chunk: %v", err)
	}
	for _, secret := range []string{"会话摘要", "标题", "正文", "用户提问"} {
		if strings.Contains(string(sealed), secret) {
			t.Fatalf("plaintext %q survived in sealed chunk", secret)
		}
	}
	// Structural fields the server indexes on must stay in the clear.
	for _, keep := range []string{`"s1"`, `"o1"`, `"p1"`, `"engram"`} {
		if !strings.Contains(string(sealed), keep) {
			t.Fatalf("structural value %s was lost", keep)
		}
	}

	opened, err := s.OpenChunk(sealed)
	if err != nil {
		t.Fatalf("open chunk: %v", err)
	}
	var back struct {
		Sessions     []map[string]any `json:"sessions"`
		Observations []map[string]any `json:"observations"`
		Prompts      []map[string]any `json:"prompts"`
	}
	if err := json.Unmarshal(opened, &back); err != nil {
		t.Fatalf("opened chunk invalid: %v", err)
	}
	if back.Sessions[0]["summary"] != "会话摘要" {
		t.Fatalf("session summary lost: %v", back.Sessions[0]["summary"])
	}
	if back.Observations[0]["title"] != "标题" || back.Observations[0]["content"] != "正文" {
		t.Fatalf("observation content lost")
	}
	if back.Prompts[0]["content"] != "用户提问" {
		t.Fatalf("prompt content lost")
	}
}

func TestSealChunkHandlesMissingSections(t *testing.T) {
	s := newTestSealer(t)
	orig := []byte(`{"observations":[{"sync_id":"o1","title":"t","content":"c"}]}`)
	sealed, err := s.SealChunk(orig)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	opened, err := s.OpenChunk(sealed)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	var back map[string][]map[string]any
	if err := json.Unmarshal(opened, &back); err != nil {
		t.Fatalf("invalid: %v", err)
	}
	if back["observations"][0]["content"] != "c" {
		t.Fatalf("round trip failed: %v", back["observations"][0])
	}
}

func TestLoadOrCreateKeyIsStableAndOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	first, err := LoadOrCreateKey(dir)
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	if len(first) != KeySize {
		t.Fatalf("key length = %d, want %d", len(first), KeySize)
	}

	fi, err := os.Stat(filepath.Join(dir, KeyFileName))
	if err != nil {
		t.Fatalf("stat key: %v", err)
	}
	if got := fi.Mode().Perm(); runtime.GOOS != "windows" && got != 0o600 {
		t.Fatalf("key file mode = %04o, want 0600", got)
	}

	// A second call must return the same key, not roll a new one -- rolling
	// would make everything already on the server unreadable.
	second, err := LoadOrCreateKey(dir)
	if err != nil {
		t.Fatalf("reload key: %v", err)
	}
	if string(first) != string(second) {
		t.Fatal("key changed between calls")
	}
}

// Every mirror test replaces the command runner; none can reach security.
func stubKeychain(t *testing.T, run func(context.Context, string, ...string) int) {
	t.Helper()
	previous := runSecurity
	findTimeout, addTimeout := keychainFindTimeout, keychainAddTimeout
	t.Cleanup(func() {
		runSecurity = previous
		keychainFindTimeout, keychainAddTimeout = findTimeout, addTimeout
	})
	runSecurity = run
	keychainFindTimeout, keychainAddTimeout = 20*time.Millisecond, 30*time.Millisecond
	t.Setenv("USER", "engram-test-account")
}

func TestMirrorToKeychainNeverOverwrites(t *testing.T) {
	calls := 0
	stubKeychain(t, func(ctx context.Context, stdin string, args ...string) int {
		calls++
		want := []string{"find-generic-password", "-s", keychainService, "-a", "engram-test-account"}
		if !reflect.DeepEqual(args, want) || stdin != "" {
			t.Fatalf("lookup = %q, stdin = %q", args, stdin)
		}
		return 0
	})
	mirrorToKeychain("YWJjZA==")
	want := 1
	if runtime.GOOS != "darwin" {
		want = 0
	}
	if calls != want {
		t.Fatalf("calls = %d, want %d", calls, want)
	}
}

func TestMirrorToKeychainAddsViaStdin(t *testing.T) {
	for _, account := range []string{"engram-test-account", ""} {
		t.Run("account="+account, func(t *testing.T) {
			calls := 0
			stubKeychain(t, func(ctx context.Context, stdin string, args ...string) int {
				calls++
				if calls == 1 {
					return 44
				}
				if !reflect.DeepEqual(args, []string{"-i"}) {
					t.Fatalf("add argv = %q, want only -i (no key or -U)", args)
				}
				name := account
				if name == "" {
					name = "engram"
				}
				want := "add-generic-password -s engram-cloud-key -a " + name + " -w YWJjZA==\n"
				if stdin != want {
					t.Fatalf("add stdin = %q, want %q", stdin, want)
				}
				return 0
			})
			t.Setenv("USER", account)
			mirrorToKeychain("YWJjZA==")
			want := 2
			if runtime.GOOS != "darwin" {
				want = 0
			}
			if calls != want {
				t.Fatalf("calls = %d, want %d", calls, want)
			}
		})
	}
}

func TestMirrorToKeychainTimeouts(t *testing.T) {
	for _, phase := range []string{"find", "add"} {
		t.Run(phase, func(t *testing.T) {
			calls := 0
			stubKeychain(t, func(ctx context.Context, stdin string, args ...string) int {
				calls++
				if phase == "add" && calls == 1 {
					return 44
				}
				limit := keychainFindTimeout
				if phase == "add" {
					limit = keychainAddTimeout
				}
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > limit {
					t.Error("command has no bounded deadline")
					return -1
				}
				<-ctx.Done()
				// Even a late success/not-found result must not trigger more work.
				return 44
			})
			start := time.Now()
			mirrorToKeychain("YWJjZA==")
			if elapsed := time.Since(start); elapsed > time.Second {
				t.Fatalf("mirror took %s, want less than 1s", elapsed)
			}
			want := 1
			if phase == "add" {
				want = 2
			}
			if runtime.GOOS != "darwin" {
				want = 0
			}
			if calls != want {
				t.Fatalf("calls = %d, want %d", calls, want)
			}
		})
	}
}

func TestMirrorToKeychainLookupErrors(t *testing.T) {
	for _, code := range []int{-1, 1, 45} {
		calls := 0
		stubKeychain(t, func(context.Context, string, ...string) int { calls++; return code })
		mirrorToKeychain("YWJjZA==")
		want := 1
		if runtime.GOOS != "darwin" {
			want = 0
		}
		if calls != want {
			t.Fatalf("exit %d: calls = %d, want %d", code, calls, want)
		}
	}
}

func TestMirrorToKeychainRejectsUnsafeInput(t *testing.T) {
	for _, input := range []struct{ account, key string }{
		{"bad account", "YWJjZA=="}, {"bad\naccount", "YWJjZA=="},
		{"-bad;command", "YWJjZA=="}, {"用户", "YWJjZA=="},
		{"safe", ""}, {"safe", "bad-key"}, {"safe", "key\ncommand"},
		{"safe", "a b"}, {"safe", "a;"},
	} {
		stubKeychain(t, func(context.Context, string, ...string) int {
			t.Fatal("unsafe input reached security")
			return -1
		})
		t.Setenv("USER", input.account)
		mirrorToKeychain(input.key)
	}
}

func TestLoadOrCreateKeyNeverCallsKeychainInTests(t *testing.T) {
	previous := runSecurity
	t.Cleanup(func() { runSecurity = previous })
	runSecurity = func(context.Context, string, ...string) int {
		t.Fatal("LoadOrCreateKey called the system keychain from a test binary")
		return -1
	}
	dir := t.TempDir()
	key, err := LoadOrCreateKey(dir)
	if err != nil {
		t.Fatalf("create isolated key: %v", err)
	}
	if len(key) != KeySize {
		t.Fatalf("key length = %d, want %d", len(key), KeySize)
	}
	info, err := os.Stat(KeyPath(dir))
	if err != nil {
		t.Fatalf("stat isolated key: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("key mode = %04o, want 0600", info.Mode().Perm())
	}
}

func TestNewSealerRejectsWrongKeySize(t *testing.T) {
	if _, err := NewSealer(make([]byte, 16)); err == nil {
		t.Fatal("accepted a 16-byte key")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
