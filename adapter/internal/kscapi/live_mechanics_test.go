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
	defer func() { _ = resp.Body.Close() }()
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

func TestLiveMechanicsAsyncActionAndChunkedUpload(t *testing.T) {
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

func TestLiveGroupsCRUD(t *testing.T) {
	endpoint, account, password, roots := liveKSCEnv(t)
	client, err := NewClient(TransportConfig{
		Endpoint:       endpoint,
		RootCAs:        roots,
		IdleLimit:      time.Minute,
		MaxSessionAge:  5 * time.Minute,
		CleanupTimeout: 3 * time.Second,
		Now:            time.Now,
		Credentials: func(context.Context) (string, string, error) {
			return account, password, nil
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	runner := NewAsyncActionRunner(AsyncActionConfig{
		Endpoint:       endpoint,
		RootCAs:        roots,
		CleanupTimeout: 3 * time.Second,
	})
	defer runner.Close()

	budget := &Budget{MaxRPCs: 40, MaxBytes: 4 << 20, ReserveRPCs: 4, ReserveBytes: 16384}
	trace := [16]byte{0x11, 0x22, 0x33}
	rootID, err := client.GroupIdGroups(t.Context(), budget, trace)
	if err != nil {
		t.Fatalf("GroupIdGroups: %v", err)
	}
	name := fmt.Sprintf("w1-live-%d", time.Now().UnixNano())
	parentID, err := client.AddGroup(t.Context(), budget, trace, rootID, name)
	if err != nil {
		t.Fatalf("AddGroup parent: %v", err)
	}
	childID, err := client.AddGroup(t.Context(), budget, trace, parentID, "sub")
	if err != nil {
		t.Fatalf("AddGroup child: %v", err)
	}
	defer func() {
		_ = client.RemoveGroup(context.Background(), budget, trace, runner, childID)
		_ = client.RemoveGroup(context.Background(), budget, trace, runner, parentID)
	}()

	if err := client.UpdateGroup(t.Context(), budget, trace, parentID, name+"-ren"); err != nil {
		t.Fatalf("UpdateGroup: %v", err)
	}
	det, err := client.GetGroupDetails(t.Context(), budget, trace, parentID)
	if err != nil || det.Name != name+"-ren" || det.ParentID != rootID {
		t.Fatalf("GetGroupDetails got %+v err=%v", det, err)
	}
	children, err := client.FindChildGroups(t.Context(), budget, trace, parentID, 10, 60)
	if err != nil || len(children.Rows) != 1 || children.Rows[0].ID != childID || !children.Exhausted {
		t.Fatalf("FindChildGroups got %+v err=%v", children, err)
	}
	// Non-empty delete must map to ErrGroupNotEmpty.
	if err := client.RemoveGroup(t.Context(), budget, trace, runner, parentID); err != ErrGroupNotEmpty {
		t.Fatalf("RemoveGroup non-empty got %v, want ErrGroupNotEmpty", err)
	}
	if err := client.RemoveGroup(t.Context(), budget, trace, runner, childID); err != nil {
		t.Fatalf("RemoveGroup child: %v", err)
	}
	if err := client.RemoveGroup(t.Context(), budget, trace, runner, parentID); err != nil {
		t.Fatalf("RemoveGroup parent: %v", err)
	}
	after, err := client.FindChildGroups(t.Context(), budget, trace, rootID, 10, 60)
	if err != nil {
		t.Fatalf("FindChildGroups baseline after: %v", err)
	}
	for _, row := range after.Rows {
		if row.ID == parentID || row.ID == childID {
			t.Fatalf("leftover group %d after cleanup", row.ID)
		}
	}
}
