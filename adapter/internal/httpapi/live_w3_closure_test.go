//go:build live

package httpapi

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLiveW3ClosureHTTP(t *testing.T) {
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1")
	}
	endpoint := strings.TrimRight(os.Getenv("KSC_LIVE_ENDPOINT"), "/")
	account := os.Getenv("KSC_LIVE_ACCOUNT")
	pwBytes, err := os.ReadFile(os.Getenv("KSC_LIVE_PASSWORD_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	pass := strings.TrimRight(string(pwBytes), "\r\n")
	caPEM, err := os.ReadFile(os.Getenv("KSC_LIVE_CA_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("bad ca")
	}
	key, err := adapter.NewReferenceKey([]byte("live-w3-closure-key-32-bytes-001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "live-w3-closure-1",
		AllowedImpacts:   []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-w3-closure-1",
		ReferenceKey:     key,
		RootCAs:          roots,
		Authorize:        policy.Authorize,
		Limits:           adapter.Limits{Timeout: 15 * time.Second, CleanupTimeout: 3 * time.Second},
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials(account, pass), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	h, err := NewHandler(HandlerConfig{
		Client:      client,
		BearerToken: "live-w3-closure-token-123",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		r := httptest.NewRequest(method, path, &buf)
		r.Header.Set("Authorization", "Bearer live-w3-closure-token-123")
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		t.Logf("%s %s -> %d %s", method, path, w.Code, strings.TrimSpace(w.Body.String()))
		return w
	}

	// Managed roots ref via facade read.
	w := call(http.MethodGet, "/v1/groups/roots", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listGroupRoots = %d", w.Code)
	}
	var rootsPage struct {
		Items []struct {
			Ref string `json:"ref"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &rootsPage); err != nil || len(rootsPage.Items) == 0 {
		t.Fatalf("decode roots: %v body=%s", err, w.Body.String())
	}
	groupRef := rootsPage.Items[0].Ref

	// Policy create/update/delete lifecycle.
	w = call(http.MethodPost, "/v1/policies", map[string]any{
		"display_name": "live-w3-probe-policy", "product": "AKVP", "version": "17.0", "group_ref": groupRef,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("createPolicy = %d body=%s", w.Code, w.Body.String())
	}
	var created struct {
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.Ref == "" {
		t.Fatalf("decode createPolicy: %v body=%s", err, w.Body.String())
	}
	defer call(http.MethodDelete, "/v1/policies/"+created.Ref, nil)
	w = call(http.MethodGet, "/v1/policies/"+created.Ref, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("getPolicy = %d", w.Code)
	}
	w = call(http.MethodGet, "/v1/policies/"+created.Ref+"/contents", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("getPolicyContents = %d body=%s", w.Code, w.Body.String())
	}
}
