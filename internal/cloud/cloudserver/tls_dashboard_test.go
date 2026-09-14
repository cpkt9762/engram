package cloudserver

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeSelfSignedCertPair(t *testing.T) (certFile, keyFile string, pool *x509.CertPool) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal private key: %v", err)
	}
	dir := t.TempDir()
	certFile = filepath.Join(dir, "server.crt")
	keyFile = filepath.Join(dir, "server.key")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(certFile, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	pool = x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certPEM) {
		t.Fatal("append self-signed cert to pool")
	}
	return certFile, keyFile, pool
}

func TestListenDuringStartupTLS(t *testing.T) {
	certFile, keyFile, pool := writeSelfSignedCertPair(t)
	startup, err := ListenDuringStartupTLS("127.0.0.1", 0, certFile, keyFile, net.Listen)
	if err != nil {
		t.Fatalf("ListenDuringStartupTLS: %v", err)
	}
	t.Cleanup(startup.Close)

	addr := startup.Addr().String()
	httpsClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool},
		},
		Timeout: 5 * time.Second,
	}

	// Before publish, HTTPS must answer 503.
	resp, err := httpsClient.Get("https://" + addr + "/health")
	if err != nil {
		t.Fatalf("HTTPS pre-publish GET: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("pre-publish status = %d, want 503", resp.StatusCode)
	}

	// Plain HTTP to the TLS listener must fail.
	plainClient := &http.Client{Timeout: 3 * time.Second}
	if resp, err := plainClient.Get("http://" + addr + "/health"); err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusServiceUnavailable {
			t.Fatalf("plain HTTP unexpectedly succeeded against TLS listener: status %d", resp.StatusCode)
		}
	}

	// Start publishes the CloudServer handler; HTTPS /health then answers 200.
	s := New(&fakeStore{}, fakeAuth{}, 0, WithHost("127.0.0.1"), WithTLS(certFile, keyFile))
	done := make(chan error, 1)
	go func() {
		done <- s.Start(startup)
	}()

	deadline := time.Now().Add(3 * time.Second)
	for {
		resp, err = httpsClient.Get("https://" + addr + "/health")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("HTTPS /health did not reach 200 before deadline: last=%v err=%v", resp, err)
		}
		time.Sleep(15 * time.Millisecond)
	}

	startup.Close()
	if err := <-done; err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("expected closed error after shutdown, got %v", err)
	}
}

func TestListenDuringStartupTLSIgnoresHalfConfiguredPair(t *testing.T) {
	for _, tc := range []struct{ cert, key string }{
		{"only.crt", ""},
		{"", "only.key"},
		{"  ", "  "},
	} {
		startup, err := ListenDuringStartupTLS("127.0.0.1", 0, tc.cert, tc.key, net.Listen)
		if err != nil {
			t.Fatalf("cert=%q key=%q: %v", tc.cert, tc.key, err)
		}
		if startup.tlsEnabled {
			startup.Close()
			t.Fatalf("cert=%q key=%q enabled TLS", tc.cert, tc.key)
		}
		client := &http.Client{Timeout: 3 * time.Second}
		resp, err := client.Get("http://" + startup.Addr().String() + "/health")
		startup.Close()
		if err != nil {
			t.Fatalf("cert=%q key=%q plain HTTP failed: %v", tc.cert, tc.key, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("cert=%q key=%q status=%d, want 503", tc.cert, tc.key, resp.StatusCode)
		}
	}
}

func TestStartRejectsTLSConfigOnPlainStartupListener(t *testing.T) {
	startup, err := ListenDuringStartupTLS("127.0.0.1", 0, "", "", net.Listen)
	if err != nil {
		t.Fatalf("ListenDuringStartup: %v", err)
	}
	defer startup.Close()

	s := New(&fakeStore{}, fakeAuth{}, 0, WithHost("127.0.0.1"), WithTLS("/tmp/server.crt", "/tmp/server.key"))
	if err := s.Start(startup); err == nil {
		t.Fatal("expected Start to reject plain startup listener when TLS cert and key are set")
	}
}

func TestWithoutDashboardDropsPreAuthRoutes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		opts     []Option
		wantCode int
	}{
		{"dashboard on", nil, http.StatusSeeOther},
		{"dashboard off", []Option{WithoutDashboard()}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := New(&fakeStore{}, fakeAuth{}, 0, tc.opts...)
			rec := httptest.NewRecorder()
			s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard/bootstrap", nil))
			if rec.Code != tc.wantCode {
				t.Fatalf("/dashboard/bootstrap = %d, want %d", rec.Code, tc.wantCode)
			}

			// /dashboard/bootstrap alone does not prove the surface is gone.
			// It is registered directly on the mux, while the main entry point
			// and the login page come from dashboard.Mount -- a guard placed
			// around only the direct HandleFunc calls would pass the check
			// above while still serving the dashboard itself.
			if tc.opts != nil {
				for _, path := range []string{
					"/dashboard",
					"/dashboard/",
					"/dashboard/login",
					"/dashboard/health",
					"/dashboard/browser/prompts",
					"/dashboard/admin/users/p1",
				} {
					rec = httptest.NewRecorder()
					s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
					if rec.Code != http.StatusNotFound {
						t.Fatalf("%s = %d with the dashboard disabled, want 404", path, rec.Code)
					}
				}
			}

			// Disabling the dashboard must not take the sync API with it.
			// The provenance routes are listed explicitly because they were
			// added upstream inside the block this patch relocates, so a
			// future merge that drops them would otherwise go unnoticed.
			for _, probe := range []struct{ method, path string }{
				{http.MethodGet, "/sync/pull"},
				{http.MethodGet, "/health"},
				{http.MethodPost, "/sync/push"},
				{http.MethodPost, "/sync/session-authorities"},
				{http.MethodPost, "/sync/prompt-pair-claims"},
				{http.MethodPost, "/sync/prompt-source-attestations"},
				{http.MethodPost, "/sync/prompt-source-attestations/verify"},
				{http.MethodPost, "/sync/mutations/push"},
				{http.MethodGet, "/sync/mutations/pull"},
			} {
				rec = httptest.NewRecorder()
				s.Handler().ServeHTTP(rec, httptest.NewRequest(probe.method, probe.path, nil))
				if rec.Code == http.StatusNotFound {
					t.Fatalf("%s %s disappeared along with the dashboard", probe.method, probe.path)
				}
			}
		})
	}
}

func TestDashboardFromEnvOptOut(t *testing.T) {
	t.Setenv("ENGRAM_CLOUD_DASHBOARD", "0")
	s := New(&fakeStore{}, fakeAuth{}, 0, WithDashboardFromEnv())
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard/bootstrap", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("/dashboard/bootstrap = %d, want 404", rec.Code)
	}
}
