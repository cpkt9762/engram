package remote

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/Gentleman-Programming/engram/v3/internal/cloud/chunkcodec"
	"github.com/Gentleman-Programming/engram/v3/internal/cloud/cloudcrypto"
	"github.com/Gentleman-Programming/engram/v3/internal/store"
	engramsync "github.com/Gentleman-Programming/engram/v3/internal/sync"
)

const (
	ordinaryOperationTimeout = 30 * time.Second
	writeChunkTimeout        = 5 * time.Minute
)

type RemoteTransport struct {
	baseURL         string
	token           string
	project         string
	httpClient      *http.Client
	writeHTTPClient *http.Client
}

// ChunkEvidenceScope identifies immutable cloud chunks without persisting the
// bearer token. Cloud assigns content-derived IDs and never overwrites an
// existing (project, chunk ID) payload.
func (rt *RemoteTransport) ChunkEvidenceScope() string {
	return rt.baseURL + "\n" + rt.project
}

type HTTPStatusError struct {
	Operation  string
	StatusCode int
	ErrorClass string
	ErrorCode  string
	Body       string
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("cloud: %s: status %d: %s", e.Operation, e.StatusCode, strings.TrimSpace(e.Body))
}

func (e *HTTPStatusError) IsAuthFailure() bool {
	return e != nil && e.StatusCode == http.StatusUnauthorized
}

func (e *HTTPStatusError) IsPolicyFailure() bool {
	return e != nil && e.StatusCode == http.StatusForbidden
}

// IsProjectNotAllowed distinguishes a project allowlist denial from other 403s.
// Legacy servers use policy_forbidden (or no code) and exactly this error body:
// forbidden: project %q is not allowed. Never infer a project from generic 403.
func (e *HTTPStatusError) IsProjectNotAllowed(project string) bool {
	if e == nil || e.StatusCode != http.StatusForbidden {
		return false
	}
	if e.ErrorCode == "project_not_allowed" {
		return true
	}
	return strings.TrimSpace(e.Body) == fmt.Sprintf("forbidden: project %q is not allowed", project)
}

func (e *HTTPStatusError) IsRepairableMigrationFailure() bool {
	return e != nil && strings.TrimSpace(strings.ToLower(e.ErrorClass)) == "repairable"
}

func (e *HTTPStatusError) IsRepairable() bool {
	return e.IsRepairableMigrationFailure()
}

func newHTTPStatusError(operation string, statusCode int, body []byte) error {
	errorClass := ""
	errorCode := ""
	message := strings.TrimSpace(string(body))
	var payload struct {
		ErrorClass string `json:"error_class"`
		ErrorCode  string `json:"error_code"`
		Error      string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		errorClass = strings.TrimSpace(payload.ErrorClass)
		errorCode = strings.TrimSpace(payload.ErrorCode)
		if msg := strings.TrimSpace(payload.Error); msg != "" {
			message = msg
		}
	}
	return &HTTPStatusError{
		Operation:  operation,
		StatusCode: statusCode,
		ErrorClass: errorClass,
		ErrorCode:  errorCode,
		Body:       message,
	}
}

func NewRemoteTransport(baseURL, token, project string) (*RemoteTransport, error) {
	normalized, token, err := validateBearerBaseURL(baseURL, token)
	if err != nil {
		return nil, err
	}
	project, _ = store.NormalizeProject(project)
	project = strings.TrimSpace(project)
	if project == "" {
		return nil, fmt.Errorf("cloud: project is required")
	}
	httpClient, err := newRemoteHTTPClient(ordinaryOperationTimeout, token)
	if err != nil {
		return nil, err
	}
	writeHTTPClient, err := newRemoteHTTPClient(writeChunkTimeout, token)
	if err != nil {
		return nil, err
	}
	return &RemoteTransport{
		baseURL:         normalized,
		token:           token,
		project:         project,
		httpClient:      httpClient,
		writeHTTPClient: writeHTTPClient,
	}, nil
}

func validateBearerBaseURL(baseURL, token string) (string, string, error) {
	normalized, err := validateBaseURL(baseURL)
	if err != nil {
		return "", "", err
	}
	token = strings.TrimSpace(token)
	if token != "" && !strings.HasPrefix(normalized, "https://") {
		return "", "", fmt.Errorf("cloud: bearer token requires an HTTPS remote URL")
	}
	return normalized, token, nil
}

// newRemoteHTTPClient builds the client both transports use.
//
// A self-hosted server usually presents a certificate no public CA signed. Go
// has no environment knob for that on macOS -- it defers to the platform
// verifier, so SSL_CERT_FILE is ignored -- and the alternative, installing the
// CA as a system trust root, would make every program on the machine trust it
// and needs sudo besides. ENGRAM_CLOUD_CA_FILE narrows that to this client.
func newRemoteHTTPClient(timeout time.Duration, token string) (*http.Client, error) {
	client := &http.Client{Timeout: timeout}
	if token != "" {
		client.CheckRedirect = func(req *http.Request, _ []*http.Request) error {
			if req.URL.Scheme != "https" {
				return fmt.Errorf("cloud: bearer token redirect requires HTTPS")
			}
			return nil
		}
	}

	caFile := strings.TrimSpace(os.Getenv("ENGRAM_CLOUD_CA_FILE"))
	if caFile == "" {
		return client, nil
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, fmt.Errorf("cloud: read ENGRAM_CLOUD_CA_FILE %q: %w", caFile, err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("cloud: ENGRAM_CLOUD_CA_FILE %q holds no usable certificate", caFile)
	}
	// Replace rather than extend the system pool: the point is to trust exactly
	// this certificate for this server, not to widen what is already trusted.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	client.Transport = transport
	return client, nil
}

func validateBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("cloud: remote url is required")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("cloud: invalid remote url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("cloud: invalid remote url: scheme must be http or https")
	}
	if parsed.Host == "" {
		return "", fmt.Errorf("cloud: invalid remote url: host is required")
	}
	if strings.TrimSpace(parsed.RawQuery) != "" {
		return "", fmt.Errorf("cloud: invalid remote url: query is not allowed")
	}
	if strings.TrimSpace(parsed.Fragment) != "" {
		return "", fmt.Errorf("cloud: invalid remote url: fragment is not allowed")
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func (rt *RemoteTransport) endpointURL(query url.Values, parts ...string) (string, error) {
	endpoint, err := url.JoinPath(rt.baseURL, parts...)
	if err != nil {
		return "", fmt.Errorf("cloud: build request url: %w", err)
	}
	if len(query) == 0 {
		return endpoint, nil
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("cloud: build request url: %w", err)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func (rt *RemoteTransport) setAuthorization(req *http.Request) {
	if rt.token == "" {
		return
	}
	req.Header.Set("Authorization", "Bearer "+rt.token)
}

func (rt *RemoteTransport) ReadManifest() (*engramsync.Manifest, error) {
	reqURL, err := rt.endpointURL(url.Values{"project": []string{rt.project}}, "sync", "pull")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloud: build manifest request: %w", err)
	}
	rt.setAuthorization(req)

	resp, err := rt.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud: fetch manifest: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, newHTTPStatusError("fetch manifest", resp.StatusCode, body)
	}

	var m engramsync.Manifest
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, fmt.Errorf("cloud: parse manifest: %w", err)
	}
	return &m, nil
}

func (rt *RemoteTransport) WriteManifest(_ *engramsync.Manifest) error {
	return nil
}

func (rt *RemoteTransport) WriteChunk(chunkID string, data []byte, entry engramsync.ChunkEntry) error {
	canonicalData, err := chunkcodec.CanonicalizeForProject(data, rt.project)
	if err != nil {
		return fmt.Errorf("cloud: canonicalize push chunk: %w", err)
	}
	canonicalChunkID := chunkcodec.ChunkID(canonicalData)
	if strings.TrimSpace(chunkID) != "" && strings.TrimSpace(chunkID) != canonicalChunkID {
		chunkID = canonicalChunkID
	}

	pushPayload, err := json.Marshal(map[string]any{
		"chunk_id":          canonicalChunkID,
		"created_by":        entry.CreatedBy,
		"client_created_at": strings.TrimSpace(entry.CreatedAt),
		"project":           rt.project,
		"data":              json.RawMessage(canonicalData),
	})
	if err != nil {
		return fmt.Errorf("cloud: marshal push request: %w", err)
	}
	body, err := chunkcodec.EncodeCompressedEnvelope(pushPayload)
	if err != nil {
		return fmt.Errorf("cloud: compress push request: %w", err)
	}
	pushURL, err := rt.endpointURL(nil, "sync", "push")
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, pushURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("cloud: build push request: %w", err)
	}
	req.Header.Set("Content-Type", chunkcodec.CompressedEnvelopeContentType())
	rt.setAuthorization(req)

	resp, err := rt.writeHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloud: push chunk %s: %w", chunkID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return newHTTPStatusError(fmt.Sprintf("push chunk %s", chunkID), resp.StatusCode, body)
	}
	return nil
}

func (rt *RemoteTransport) ReadChunk(chunkID string) ([]byte, error) {
	reqURL, err := rt.endpointURL(url.Values{"project": []string{rt.project}}, "sync", "pull", chunkID)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloud: build pull request: %w", err)
	}
	req.Header.Set("Accept", chunkcodec.CompressedEnvelopeContentType())
	rt.setAuthorization(req)
	resp, err := rt.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud: pull chunk %s: %w", chunkID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, engramsync.ErrChunkNotFound
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, newHTTPStatusError(fmt.Sprintf("pull chunk %s", chunkID), resp.StatusCode, body)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cloud: read chunk %s response: %w", chunkID, err)
	}
	if len(data) == 0 {
		return nil, errors.New("cloud: empty chunk payload")
	}
	compressed, err := chunkcodec.IsCompressedEnvelopeContentType(resp.Header.Get("Content-Type"))
	if err != nil {
		return nil, fmt.Errorf("cloud: parse chunk response encoding: %w", err)
	}
	if compressed {
		data, err = chunkcodec.DecodeCompressedEnvelope(data, chunkcodec.DefaultMaxDecodedBytes)
		if err != nil {
			return nil, fmt.Errorf("cloud: decode compressed chunk %s: %w", chunkID, err)
		}
	}
	return data, nil
}

type MutationEntry struct {
	Project   string          `json:"project"`
	Entity    string          `json:"entity"`
	EntityKey string          `json:"entity_key"`
	Op        string          `json:"op"`
	Payload   json.RawMessage `json:"payload"`
}

type PushMutationsResult struct {
	AcceptedSeqs []int64 `json:"accepted_seqs"`
}

type PulledMutation struct {
	Seq        int64           `json:"seq"`
	Project    string          `json:"project"`
	Entity     string          `json:"entity"`
	EntityKey  string          `json:"entity_key"`
	Op         string          `json:"op"`
	Payload    json.RawMessage `json:"payload"`
	OccurredAt string          `json:"occurred_at"`
}

type PullMutationsResponse struct {
	Mutations []PulledMutation `json:"mutations"`
	HasMore   bool             `json:"has_more"`
	LatestSeq int64            `json:"latest_seq"`
}

func (rt *RemoteTransport) PushMutations(_ []MutationEntry) (*PushMutationsResult, error) {
	return nil, fmt.Errorf("cloud: mutation push is not available in this release")
}

func (rt *RemoteTransport) PullMutations(_ int64, _ int) (*PullMutationsResponse, error) {
	return nil, fmt.Errorf("cloud: mutation pull is not available in this release")
}

// ─── MutationTransport ────────────────────────────────────────────────────────

// MutationTransport handles push/pull of fine-grained mutations to the cloud server.
// Unlike RemoteTransport (which handles chunk-level sync), this operates on the
// mutation journal and supports cursor-based pull.
type MutationTransport struct {
	baseURL    string
	token      string
	httpClient *http.Client
	sealer     *cloudcrypto.Sealer
}

// NewMutationTransport creates a MutationTransport. baseURL must be a valid HTTP(S) URL;
// bearer-token transports require HTTPS.
func NewMutationTransport(baseURL, token string) (*MutationTransport, error) {
	normalized, token, err := validateBearerBaseURL(baseURL, token)
	if err != nil {
		return nil, err
	}
	httpClient, err := newRemoteHTTPClient(ordinaryOperationTimeout, token)
	if err != nil {
		return nil, err
	}
	return &MutationTransport{
		baseURL:    normalized,
		token:      token,
		httpClient: httpClient,
	}, nil
}

// RegisterSessionAuthority registers a session under its owner project.
func (mt *MutationTransport) RegisterSessionAuthority(sessionID, ownerProject string) error {
	return mt.postProvenance("register session authority", "session-authorities", struct {
		SessionID string `json:"session_id"`
		Project   string `json:"project"`
	}{sessionID, ownerProject})
}

// ClaimPromptPair binds a source inbox to a prompt sync identity.
func (mt *MutationTransport) ClaimPromptPair(sessionID, sourceInboxID, syncID, ownerProject, promptProject string) error {
	return mt.postProvenance("claim prompt pair", "prompt-pair-claims", struct {
		SessionID     string `json:"session_id"`
		SourceInboxID string `json:"source_inbox_id"`
		SyncID        string `json:"sync_id"`
		OwnerProject  string `json:"owner_project"`
		Project       string `json:"project"`
	}{sessionID, sourceInboxID, syncID, ownerProject, promptProject})
}

// AttestPromptSource records the server-issued identity for a prompt source.
func (mt *MutationTransport) AttestPromptSource(sessionID, sourceInboxID, syncID, ownerProject, promptProject string) (int64, error) {
	const operation = "attest prompt source"
	for _, field := range []string{sessionID, sourceInboxID, syncID, ownerProject, promptProject} {
		if strings.TrimSpace(field) == "" {
			return 0, fmt.Errorf("cloud: %s: all fields are required", operation)
		}
	}
	body, err := json.Marshal(struct {
		SessionID     string `json:"session_id"`
		SourceInboxID string `json:"source_inbox_id"`
		SyncID        string `json:"sync_id"`
		OwnerProject  string `json:"owner_project"`
		PromptProject string `json:"prompt_project"`
	}{sessionID, sourceInboxID, syncID, ownerProject, promptProject})
	if err != nil {
		return 0, fmt.Errorf("cloud: marshal %s: %w", operation, err)
	}
	req, err := http.NewRequest(http.MethodPost, mt.baseURL+"/sync/prompt-source-attestations", bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("cloud: build %s request", operation)
	}
	req.Header.Set("Content-Type", "application/json")
	mt.setAuthorization(req)
	resp, err := mt.httpClient.Do(req)
	if err != nil {
		// HTTP client errors may include server-controlled URLs or redirect text.
		return 0, fmt.Errorf("cloud: %s request failed", operation)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return 0, &HTTPStatusError{Operation: operation, StatusCode: resp.StatusCode, Body: http.StatusText(resp.StatusCode)}
	}
	const maxResponseBytes = 64 << 10
	response, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(response) > maxResponseBytes {
		return 0, fmt.Errorf("cloud: invalid %s response", operation)
	}
	var result struct {
		Status        string `json:"status"`
		AttestationID int64  `json:"attestation_id"`
	}
	decoder := json.NewDecoder(bytes.NewReader(response))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil || result.Status != "ok" || result.AttestationID <= 0 {
		return 0, fmt.Errorf("cloud: invalid %s response", operation)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return 0, fmt.Errorf("cloud: invalid %s response", operation)
	}
	return result.AttestationID, nil
}

func (mt *MutationTransport) postProvenance(operation, path string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("cloud: marshal %s: %w", operation, err)
	}
	req, err := http.NewRequest(http.MethodPost, mt.baseURL+"/sync/"+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("cloud: build %s request: %w", operation, err)
	}
	req.Header.Set("Content-Type", "application/json")
	mt.setAuthorization(req)
	resp, err := mt.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloud: %s: %w", operation, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		response, _ := io.ReadAll(resp.Body)
		return newProvenanceHTTPStatusError(operation, resp.StatusCode, response)
	}
	var result struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Status != "ok" {
		return fmt.Errorf("cloud: invalid %s response", operation)
	}
	return nil
}

// EnableSealing loads the key from dataDir so outbound mutation payloads are
// encrypted and inbound ones decrypted.
//
// The caller must treat an error here as fatal for cloud sync. Continuing
// without a sealer would push plaintext to the server, which is the exact
// outcome the encryption exists to prevent, and it would do so silently.
func (mt *MutationTransport) EnableSealing(dataDir string) error {
	if cloudcrypto.Disabled() {
		return nil
	}
	key, err := cloudcrypto.LoadOrCreateKey(dataDir)
	if err != nil {
		return fmt.Errorf("cloud: load sealing key: %w", err)
	}
	sealer, err := cloudcrypto.NewSealer(key)
	if err != nil {
		return fmt.Errorf("cloud: build sealer: %w", err)
	}
	mt.sealer = sealer
	return nil
}

// sealEntries returns a copy of the batch with content fields encrypted. The
// input is left untouched: it belongs to the caller's mutation journal and a
// retry must be able to re-seal from the original.
func (mt *MutationTransport) sealEntries(entries []MutationEntry) ([]MutationEntry, error) {
	if mt.sealer == nil {
		return entries, nil
	}
	out := make([]MutationEntry, len(entries))
	copy(out, entries)
	for i := range out {
		sealed, err := mt.sealer.SealMutationPayload(out[i].Entity, out[i].Payload)
		if err != nil {
			return nil, fmt.Errorf("cloud: seal mutation %s/%s: %w", out[i].Entity, out[i].EntityKey, err)
		}
		out[i].Payload = sealed
	}
	return out, nil
}

// openPulled decrypts a pulled batch in place.
func (mt *MutationTransport) openPulled(muts []PulledMutation) error {
	if mt.sealer == nil {
		return nil
	}
	for i := range muts {
		opened, err := mt.sealer.OpenMutationPayload(muts[i].Entity, muts[i].Payload)
		if err != nil {
			return fmt.Errorf("cloud: open mutation %s/%s: %w", muts[i].Entity, muts[i].EntityKey, err)
		}
		muts[i].Payload = opened
	}
	return nil
}

// Recognize only the claim route's explicit authority code; retain the existing
// mutation 404 mapping for absent routes and every other response.
func newProvenanceHTTPStatusError(operation string, status int, body []byte) error {
	parsed := newHTTPStatusError(operation, status, body).(*HTTPStatusError)
	if status == http.StatusNotFound && parsed.ErrorCode == "session_authority_unavailable" && operation == "claim prompt pair" {
		return parsed
	}
	return newMutationHTTPStatusError(operation, status, body)
}

func (mt *MutationTransport) setAuthorization(req *http.Request) {
	if mt.token != "" {
		req.Header.Set("Authorization", "Bearer "+mt.token)
	}
}

// PushMutations POSTs a batch of mutations to the cloud server.
// REQ-200: 404 → reason_code=server_unsupported; 401 → IsAuthFailure.
func (mt *MutationTransport) PushMutations(entries []MutationEntry) ([]int64, error) {
	sealed, err := mt.sealEntries(entries)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{"entries": sealed})
	if err != nil {
		return nil, fmt.Errorf("cloud: marshal mutation push: %w", err)
	}

	reqURL := mt.baseURL + "/sync/mutations/push"
	req, err := http.NewRequest(http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("cloud: build mutation push request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	mt.setAuthorization(req)

	resp, err := mt.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud: mutation push: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		statusErr := newMutationHTTPStatusError("mutation push", resp.StatusCode, respBody)
		return nil, statusErr
	}

	var result struct {
		AcceptedSeqs []int64 `json:"accepted_seqs"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("cloud: decode mutation push response: %w", err)
	}
	return result.AcceptedSeqs, nil
}

// PullMutations fetches mutations from the cloud server since the given sequence.
// REQ-201: 404 → reason_code=server_unsupported; 401 → IsAuthFailure.
func (mt *MutationTransport) PullMutations(sinceSeq int64, limit int) (*PullMutationsResponse, error) {
	reqURL := fmt.Sprintf("%s/sync/mutations/pull?since_seq=%d&limit=%d", mt.baseURL, sinceSeq, limit)
	req, err := http.NewRequest(http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("cloud: build mutation pull request: %w", err)
	}
	mt.setAuthorization(req)

	resp, err := mt.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud: mutation pull: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		statusErr := newMutationHTTPStatusError("mutation pull", resp.StatusCode, respBody)
		return nil, statusErr
	}

	var result PullMutationsResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("cloud: decode mutation pull response: %w", err)
	}
	if err := mt.openPulled(result.Mutations); err != nil {
		return nil, err
	}
	return &result, nil
}

// newMutationHTTPStatusError creates an HTTPStatusError for mutation transport operations.
// REQ-214: 404 → ErrorCode="server_unsupported".
func newMutationHTTPStatusError(operation string, statusCode int, body []byte) error {
	// Try to parse standard error envelope first.
	var payload struct {
		ErrorClass string `json:"error_class"`
		ErrorCode  string `json:"error_code"`
		Error      string `json:"error"`
	}
	message := strings.TrimSpace(string(body))
	if err := json.Unmarshal(body, &payload); err == nil {
		if msg := strings.TrimSpace(payload.Error); msg != "" {
			message = msg
		}
	}

	// REQ-214 + BC3: 404 maps to server_unsupported and emits an operator warning.
	errorCode := strings.TrimSpace(payload.ErrorCode)
	if statusCode == http.StatusNotFound {
		errorCode = "server_unsupported"
		log.Printf("[autosync] cloud mutation endpoint returned 404 (server_unsupported); deploy the new server first before enabling ENGRAM_CLOUD_AUTOSYNC=1")
	}

	return &HTTPStatusError{
		Operation:  operation,
		StatusCode: statusCode,
		ErrorClass: strings.TrimSpace(payload.ErrorClass),
		ErrorCode:  errorCode,
		Body:       message,
	}
}
