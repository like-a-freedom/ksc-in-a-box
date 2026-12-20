package kscapitest

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestPeerRoundTripAndCleanup(t *testing.T) {
	var client *http.Client
	var url string
	t.Run("with peer", func(t *testing.T) {
		peer := NewPeer(t)
		peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, _ Call) {
			writeJSON(t, w, map[string]any{"PxgRetVal": 0})
		})
		client = &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: peer.CertPool(), MinVersion: tls.VersionTLS12},
		}}
		url = peer.Endpoint() + "/api/v1.0/HostGroup.GroupIdGroups"
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, bytes.NewBufferString("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer func() {
			if err := resp.Body.Close(); err != nil {
				t.Errorf("close response body: %v", err)
			}
		}()
		body, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != http.StatusOK || string(bytes.TrimSpace(body)) != `{"PxgRetVal":0}` {
			t.Fatalf("response: status %d, body %s, error %v", resp.StatusCode, body, err)
		}
		calls := peer.Calls()
		if len(calls) != 1 || calls[0].Method != "/api/v1.0/HostGroup.GroupIdGroups" {
			t.Fatal("expected one recorded group read")
		}
	})
	if client == nil || t.Failed() {
		return
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := client.Do(req); err == nil {
		t.Error("TLS peer is still accepting requests after its test returned")
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
	} else if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("peer did not close the listener promptly: %v", err)
	}
}
