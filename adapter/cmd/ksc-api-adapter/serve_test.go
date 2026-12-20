package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestRunServeRootsAndBoundedShutdown(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call kscapitest.Call) {
		switch {
		case strings.HasSuffix(call.Method, "/Session.StartSession"):
			kscapitest.WriteSession(t, w, "serve-session")
		case strings.HasSuffix(call.Method, "/Session.EndSession"):
			writeKSCOK(t, w)
		case strings.HasSuffix(call.Method, "/HostGroup.GroupIdGroups"):
			_, err := io.WriteString(w, `{"PxgRetVal":100}`)
			if err != nil {
				t.Errorf("write managed group ID: %v", err)
			}
		case strings.HasSuffix(call.Method, "/HostGroup.GroupIdUnassigned"):
			_, err := io.WriteString(w, `{"PxgRetVal":200}`)
			if err != nil {
				t.Errorf("write unassigned group ID: %v", err)
			}
		case strings.HasSuffix(call.Method, "/HostGroup.GetGroupInfoEx"):
			kscapitest.WriteGroupInfo(t, w, call, "Test Group")
		default:
			t.Errorf("unexpected KSC method %q", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	caPath := filepath.Join(t.TempDir(), "ksc-ca.pem")
	if err := os.WriteFile(caPath, peer.CertificatePEM(), 0o644); err != nil {
		t.Fatal(err)
	}
	passwordPath := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(passwordPath, []byte("reader secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	adapterDir := filepath.Join(t.TempDir(), "adapter")
	listen := freeTCPAddress(t)
	if err := runCommand(t.Context(), []string{"init", "--dir", adapterDir, "--listen", listen, "--endpoint", peer.Endpoint(), "--account", "reader", "--password-file", passwordPath, "--ca-file", caPath}, io.Discard); err != nil {
		t.Fatalf("runInit() = %v", err)
	}
	// Operators often write reference.key with a trailing newline.
	refKeyPath := filepath.Join(adapterDir, "reference.key")
	refKeyBytes, err := os.ReadFile(refKeyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(refKeyPath, append(refKeyBytes, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(adapterDir, "config.json")
	var logs bytes.Buffer
	stop := startTestService(t, configPath, &logs, 5*time.Second)
	localCertificate, err := os.ReadFile(filepath.Join(adapterDir, "tls.crt"))
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(localCertificate) {
		t.Fatal("could not trust generated local certificate in test client")
	}
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}, Timeout: time.Second}
	tokenBytes, err := os.ReadFile(filepath.Join(adapterDir, "operator.token"))
	if err != nil {
		t.Fatal(err)
	}
	defer client.CloseIdleConnections()
	// Force net/http's TLS handshake error path through the same safe logger.
	badClient, err := net.DialTimeout("tcp", listen, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := badClient.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(badClient, "GET /peer-path-canary HTTP/1.0\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, badClient); err != nil {
		t.Fatal(err)
	}
	if err := badClient.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://"+listen+"/v1/groups/roots", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tokenBytes)))
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET /v1/groups/roots: %v", err)
	}
	if closeErr := response.Body.Close(); closeErr != nil {
		t.Errorf("close roots response: %v", closeErr)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/groups/roots status = %d, want 200", response.StatusCode)
	}
	calls := peer.Calls()
	if len(calls) != 5 {
		t.Fatalf("KSC calls = %d, want session start and four roots calls: %+v", len(calls), calls)
	}
	stop()
	if conn, err := net.DialTimeout("tcp", listen, time.Second); err == nil {
		if err := conn.Close(); err != nil {
			t.Errorf("close unexpected connection: %v", err)
		}
		t.Fatal("HTTPS server still accepted connections after shutdown")
	}
	events := make(map[string]int)
	for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		var record struct {
			Event  string `json:"msg"`
			Time   string `json:"time"`
			Method string `json:"method"`
		}
		if err := json.Unmarshal(line, &record); err != nil || !strings.HasSuffix(record.Time, "Z") {
			t.Fatalf("expected JSON logs with UTC timestamps, err=%v", err)
		}
		events[record.Event]++
		if record.Event == "ksc_rpc" {
			events[record.Method]++
		}
	}
	for _, event := range []string{"https_server_error", "service_started", "service_draining", "service_stopped", "Session.StartSession", "Session.EndSession"} {
		if events[event] != 1 {
			t.Errorf("%s count=%d, want 1", event, events[event])
		}
	}
	for _, canary := range []string{"peer-path-canary", "127.0.0.1", "serve-session", "reader secret", string(tokenBytes), string(refKeyBytes), "Test Group", "handshake error"} {
		if strings.Contains(logs.String(), canary) {
			t.Fatal("server logs included non-allowlisted text")
		}
	}
}

func writeKSCOK(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	_, err := io.WriteString(w, `{}`)
	if err != nil {
		t.Errorf("write KSC success response: %v", err)
	}
}

func freeTCPAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

// startTestService exercises the actual command dispatcher and configured
// health probe. The explicit stop joins the server before inspecting logs or
// reusing the listener. Cleanup also joins it after a failed assertion.
func startTestService(t *testing.T, path string, logs io.Writer, timeout time.Duration) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	var serveErr error
	go func() {
		defer close(done)
		serveErr = runCommand(ctx, []string{"serve", "--config", path, "--debug"}, logs)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	readyCtx, finish := context.WithTimeout(ctx, timeout)
	defer finish()
	for {
		err := runCommand(readyCtx, []string{"healthcheck", "--config", path}, io.Discard)
		if err == nil {
			break
		}
		select {
		case <-done:
			t.Fatalf("serve stopped before becoming ready: %v (probe error=%v)", serveErr, err)
		case <-readyCtx.Done():
			t.Fatalf("service did not become ready: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
	}
	return func() {
		t.Helper()
		cancel()
		select {
		case <-done:
			if serveErr != nil {
				t.Fatalf("stop service: %v", serveErr)
			}
		case <-time.After(timeout):
			t.Fatalf("service did not stop within %s", timeout)
		}
	}
}
