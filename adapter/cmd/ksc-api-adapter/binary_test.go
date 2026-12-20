//go:build live

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

// The controlled peer and the executable share only loopback, even in Docker.
// Hold the chunk response until SIGTERM reaches the HTTPS drain path.
func TestBinaryShutdownDuringSearch(t *testing.T) {
	binary := os.Getenv("KSC_TEST_BINARY")
	if binary == "" {
		t.Skip("set KSC_TEST_BINARY to exercise an executable against a local TLS peer")
	}
	peer := kscapitest.NewPeer(t)
	work := t.TempDir()
	dir := filepath.Join(work, "adapter")
	password := filepath.Join(work, "password")
	ca := filepath.Join(work, "peer.pem")
	if err := os.WriteFile(password, []byte("offline-password-canary"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ca, peer.CertificatePEM(), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	listen := freeTCPAddress(t)
	init := exec.CommandContext(ctx, binary, "init", "--dir", dir, "--listen", listen,
		"--endpoint", peer.Endpoint(), "--account", "offline-reader", "--password-file", password, "--ca-file", ca)
	if err := init.Run(); err != nil {
		t.Fatalf("binary init: %v", err)
	}

	logs := &lifecycleLog{started: make(chan struct{}), draining: make(chan struct{})}
	cmd := exec.CommandContext(ctx, binary, "serve", "--config", filepath.Join(dir, "config.json"), "--debug")
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			if err := cmd.Wait(); err != nil {
				t.Logf("aborted test process: %v", err)
			}
		}
	}()
	select {
	case <-logs.started:
	case <-ctx.Done():
		t.Fatal("binary did not start before the deadline")
	}

	scriptShutdownPeer(ctx, t, peer, cmd.Process, logs.draining)
	client := liveHTTPClient(t, dir)
	token := string(liveFile(t, dir, "operator.token"))
	roots := liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/groups/roots", token, nil, http.StatusOK)
	_, unassigned := liveRoots(t, roots)
	page := checkLivePage(t, liveSearch(t, client, listen, token, unassigned, 1), 1)
	if len(page.Items) != 1 || page.Coverage != "complete" {
		t.Fatal("shutdown lost the search result")
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	calls := peer.Calls()
	methods := make([]string, 0, len(calls))
	for _, call := range calls {
		methods = append(methods, strings.TrimPrefix(call.Method, "/api/v1.0/"))
	}
	want := []string{"HostGroup.FindHosts", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release", "Session.EndSession"}
	if len(methods) < len(want) || !slices.Equal(methods[len(methods)-len(want):], want) {
		t.Fatalf("unexpected shutdown sequence: %v", methods)
	}
	if !bytes.Contains(logs.data.Bytes(), []byte(`"msg":"service_stopped"`)) ||
		bytes.Contains(logs.data.Bytes(), []byte(`"cleanup":"unconfirmed"`)) {
		t.Fatal("missing clean shutdown evidence")
	}
}

func scriptShutdownPeer(ctx context.Context, t *testing.T, peer *kscapitest.Peer, process *os.Process, draining <-chan struct{}) {
	t.Helper()
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch strings.TrimPrefix(call.Method, "/api/v1.0/") {
		case "Session.StartSession":
			kscapitest.WriteSession(t, w, "shutdown-session")
		case "HostGroup.GroupIdGroups", "HostGroup.GroupIdUnassigned":
			group := 0
			if strings.HasSuffix(call.Method, "GroupIdUnassigned") {
				group = 1
			}
			if err := json.NewEncoder(w).Encode(map[string]int{"PxgRetVal": group}); err != nil {
				t.Errorf("write group ID: %v", err)
			}
		case "HostGroup.GetGroupInfoEx":
			kscapitest.WriteGroupInfo(t, w, call, "root")
		case "HostGroup.FindHosts":
			if err := json.NewEncoder(w).Encode(map[string]any{"PxgRetVal": 1, "strAccessor": "shutdown-handle"}); err != nil {
				t.Errorf("write accessor: %v", err)
			}
		case "ChunkAccessor.GetItemsChunk":
			if err := process.Signal(syscall.SIGTERM); err != nil {
				t.Errorf("signal adapter: %v", err)
				return
			}
			select {
			case <-draining:
			case <-r.Context().Done():
				t.Error("adapter aborted the active chunk before draining")
				return
			case <-ctx.Done():
				t.Error("adapter never entered drain")
				return
			}
			kscapitest.WriteChunk(t, w, []map[string]any{{
				"KLHST_WKS_HOSTNAME": "device", "KLHST_WKS_GROUPID": 1,
				"KLVSRV_ID": 0, "KLHST_WKS_DN": "example",
			}})
		case "ChunkAccessor.Release", "Session.EndSession":
			writeKSCOK(t, w)
		default:
			t.Errorf("unexpected RPC %q", call.Method)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
}

// os/exec serializes stderr writes. Whole log lines may span several writes.
// Read data from the test only after Wait has joined the copy goroutine.
type lifecycleLog struct {
	data              bytes.Buffer
	started, draining chan struct{}
}

func (l *lifecycleLog) Write(p []byte) (int, error) {
	n, err := l.data.Write(p)
	for event, ready := range map[string]chan struct{}{"service_started": l.started, "service_draining": l.draining} {
		select {
		case <-ready:
			continue
		default:
			if bytes.Contains(l.data.Bytes(), []byte(`"msg":"`+event+`"`)) {
				close(ready)
			}
		}
	}
	return n, err
}
