//go:build live

package kscapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func liveKSCEnv(t *testing.T) (endpoint, account, password string, roots *x509.CertPool) {
	t.Helper()
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1 to run opt-in live KSC 17 engine tests")
	}
	endpoint = strings.TrimRight(os.Getenv("KSC_LIVE_ENDPOINT"), "/")
	account = os.Getenv("KSC_LIVE_ACCOUNT")
	pwFile := os.Getenv("KSC_LIVE_PASSWORD_FILE")
	caFile := os.Getenv("KSC_LIVE_CA_FILE")
	if endpoint == "" || account == "" || pwFile == "" || caFile == "" {
		t.Fatal("KSC_LIVE_ENDPOINT, KSC_LIVE_ACCOUNT, KSC_LIVE_PASSWORD_FILE, and KSC_LIVE_CA_FILE are required")
	}
	pwBytes, err := os.ReadFile(pwFile)
	if err != nil {
		t.Fatalf("read password file: %v", err)
	}
	caBytes, err := os.ReadFile(caFile)
	if err != nil {
		t.Fatalf("read CA file: %v", err)
	}
	roots = x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caBytes) {
		t.Fatal("failed to parse CA certificate")
	}
	return endpoint, account, strings.TrimSpace(string(pwBytes)), roots
}

func livePost(t *testing.T, hc *http.Client, endpoint, path, sessionID, auth string, body any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal %s: %v", path, err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, endpoint+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("request %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if sessionID != "" {
		req.Header.Set("X-KSC-Session", sessionID)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("call %s: %v", path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s returned HTTP %d: %s", path, resp.StatusCode, string(data))
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return out
}

func TestLiveW0AsyncActionAndChunkedUpload(t *testing.T) {
	endpoint, account, password, roots := liveKSCEnv(t)
	tr := &http.Transport{
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
		MaxIdleConns:        2,
		MaxIdleConnsPerHost: 2,
	}
	defer tr.CloseIdleConnections()
	hc := &http.Client{Transport: tr, Timeout: 30 * time.Second}

	auth := fmt.Sprintf(`KSCBasic user=%q, pass=%q, internal="1"`,
		base64.StdEncoding.EncodeToString([]byte(account)),
		base64.StdEncoding.EncodeToString([]byte(password)),
	)
	start := livePost(t, hc, endpoint, MethodStartSession, "", auth, map[string]any{})
	sessionID, _ := start["PxgRetVal"].(string)
	if sessionID == "" {
		t.Fatalf("StartSession did not return session id: %+v", start)
	}
	defer func() {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint+MethodEndSession, bytes.NewReader([]byte("{}")))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-KSC-Session", sessionID)
			if resp, err := hc.Do(req); err == nil {
				_ = resp.Body.Close()
			}
		}
	}()

	// 1. Live AsyncActionRunner against HostGroup.FindHostsAsync
	fha := livePost(t, hc, endpoint, "/api/v1.0/HostGroup.FindHostsAsync", sessionID, "", map[string]any{
		"wstrFilter":        "",
		"vecFieldsToReturn": []string{AttrHostName},
		"vecFieldsToOrder":  []string{},
		"pParams":           map[string]any{ParamCurVSOnly: true},
		"lMaxLifeTime":      60,
	})
	actionGUID, _ := fha["strRequestId"].(string)
	if actionGUID == "" {
		t.Fatalf("FindHostsAsync missing strRequestId: %+v", fha)
	}
	runner := NewAsyncActionRunner(AsyncActionConfig{
		Endpoint:       endpoint,
		RootCAs:        roots,
		CleanupTimeout: 3 * time.Second,
	})
	defer runner.Close()
	res, err := runner.Poll(t.Context(), sessionID, actionGUID, nil)
	if err != nil {
		t.Fatalf("AsyncActionRunner.Poll live: %v", err)
	}
	if res.Outcome != ActionSucceeded {
		t.Fatalf("AsyncActionRunner.Poll outcome = %q, want succeeded (stateData=%s)", res.Outcome, string(res.StateData))
	}

	// 2. Live UploadChunked against FilesAcceptor.InitiateFileUpload -> PUT /FTFU/... -> CancelFileUpload
	payload := bytes.Repeat([]byte("ksc-live-w0-upload-check-"), 16)
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	initResp := livePost(t, hc, endpoint, MethodInitiateFileUpload, sessionID, "", map[string]any{
		"bIsArchive": false,
		"qwFileSize": len(payload),
	})
	fileID, _ := initResp["wstrFileId"].(string)
	uploadPath, _ := initResp["wstrUploadURL"].(string)
	if fileID == "" || uploadPath == "" {
		t.Fatalf("InitiateFileUpload missing wstrFileId/wstrUploadURL: %+v", initResp)
	}
	cancelUpload := func(ctx context.Context) error {
		raw, _ := json.Marshal(map[string]string{"wstrFileId": fileID})
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+MethodCancelFileUpload, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-KSC-Session", sessionID)
		resp, err := hc.Do(req)
		if err != nil {
			return err
		}
		_ = resp.Body.Close()
		return nil
	}
	defer func() {
		_ = cancelUpload(context.Background())
	}()

	uploadTr := &http.Transport{
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
		MaxIdleConns:        1,
		MaxIdleConnsPerHost: 1,
		MaxConnsPerHost:     1,
	}
	defer uploadTr.CloseIdleConnections()
	uploadClient := &http.Client{Transport: uploadTr, Timeout: 30 * time.Second}

	upRes, err := UploadChunked(t.Context(), UploadConfig{
		UploadURL:      endpoint + uploadPath,
		SessionID:      sessionID,
		HTTPClient:     uploadClient,
		Reader:         bytes.NewReader(payload),
		ContentLength:  int64(len(payload)),
		MaxUploadBytes: 1 << 20,
		ChunkSize:      256,
		ExpectedSHA256: hexSum,
		CleanupTimeout: 3 * time.Second,
		CancelUpload:   cancelUpload,
	})
	if err != nil {
		t.Fatalf("UploadChunked live: %v", err)
	}
	if upRes.BytesSent != int64(len(payload)) || upRes.SHA256 != hexSum {
		t.Fatalf("UploadChunked result mismatch: got %+v, want bytes=%d sha256=%s", upRes, len(payload), hexSum)
	}
}
