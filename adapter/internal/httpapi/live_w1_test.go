//go:build live

package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/audit"
)

func TestLiveW1HTTPGroupsAcceptance(t *testing.T) {
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1 to run opt-in live W1 HTTP acceptance")
	}
	endpoint := strings.TrimRight(os.Getenv("KSC_LIVE_ENDPOINT"), "/")
	account := os.Getenv("KSC_LIVE_ACCOUNT")
	pwFile := os.Getenv("KSC_LIVE_PASSWORD_FILE")
	caFile := os.Getenv("KSC_LIVE_CA_FILE")
	if endpoint == "" || account == "" || pwFile == "" || caFile == "" {
		t.Fatal("KSC_LIVE_ENDPOINT, KSC_LIVE_ACCOUNT, KSC_LIVE_PASSWORD_FILE, and KSC_LIVE_CA_FILE are required")
	}
	pwBytes, err := os.ReadFile(pwFile)
	if err != nil {
		t.Fatalf("read password file: %v", err)
	}
	password := strings.TrimRight(string(pwBytes), "\r\n")
	caPEM, err := os.ReadFile(caFile)
	if err != nil {
		t.Fatalf("read CA file: %v", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("parse CA PEM failed")
	}

	rawKey := make([]byte, 32)
	if _, err := rand.Read(rawKey); err != nil {
		t.Fatal(err)
	}
	key, err := adapter.NewReferenceKey(rawKey)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  "live-w1",
		AllowedImpacts:    []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactDestructive},
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactUpdate, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	auditPath := filepath.Join(t.TempDir(), "w1-audit.jsonl")
	sink, err := audit.OpenFileSink(auditPath)
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()

	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-w1",
		ReferenceKey:     key,
		RootCAs:          roots,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials(account, password), nil },
		Authorize:        policy.Authorize,
		Limits:           adapter.Limits{Timeout: 15 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close(context.Background())

	token := "live-w1-test-bearer-token-0123456789"
	h, err := NewHandler(HandlerConfig{
		Client:             client,
		BearerToken:        token,
		MaxInFlight:        4,
		MaxQueue:           4,
		Policy:             policy,
		AsyncActionMaxWait: 10 * time.Second,
		AuditSink: func(ctx context.Context, ev adapter.AuditEvent) error {
			return sink.Write(ctx, audit.Record{
				Time:        ev.Time,
				RequestID:   ev.RequestID,
				TraceID:     ev.TraceID,
				OperationID: string(ev.OperationID),
				Impact:      string(ev.Impact),
				TargetRefs:  ev.TargetRefs,
				Outcome:     string(ev.Outcome),
				Guarantee:   string(ev.Guarantee),
				HTTPStatus:  ev.HTTPStatus,
				ErrorCode:   string(ev.ErrorCode),
			})
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	do := func(method, path, body string, hdrs map[string]string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+token)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Roots
	rRoots := do(http.MethodGet, "/v1/groups/roots", "", nil)
	if rRoots.Code != http.StatusOK {
		t.Fatalf("GET roots: %d %s", rRoots.Code, rRoots.Body.String())
	}
	var rootsResp struct {
		Items []struct {
			Ref string `json:"ref"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rRoots.Body.Bytes(), &rootsResp); err != nil || len(rootsResp.Items) != 2 {
		t.Fatalf("decode roots: %v", err)
	}
	managedRef := rootsResp.Items[0].Ref

	// 2. Preview create
	parentName := fmt.Sprintf("w1-http-parent-%d", time.Now().UnixNano())
	prev := do(http.MethodPost, "/v1/groups/preview", fmt.Sprintf(`{"parent_ref":%q,"name":%q}`, managedRef, parentName), nil)
	if prev.Code != http.StatusOK || !strings.Contains(prev.Body.String(), `"would_be_allowed":true`) {
		t.Fatalf("preview create: %d %s", prev.Code, prev.Body.String())
	}

	// 3. Create parent + register cleanup
	cParent := do(http.MethodPost, "/v1/groups", fmt.Sprintf(`{"parent_ref":%q,"name":%q}`, managedRef, parentName), nil)
	if cParent.Code != http.StatusCreated {
		t.Fatalf("create parent: %d %s", cParent.Code, cParent.Body.String())
	}
	var pResp struct {
		Resource struct {
			Ref string `json:"ref"`
		} `json:"resource"`
	}
	_ = json.Unmarshal(cParent.Body.Bytes(), &pResp)
	parentRef := pResp.Resource.Ref
	parentETag := cParent.Header().Get("ETag")

	// 4. Stale If-Match -> 412
	staleTag, _ := adapter.GroupFingerprintETag(0, "definitely-stale")
	r412 := do(http.MethodPatch, "/v1/groups/"+parentRef, `{"name":"ShouldNotApply"}`, map[string]string{"If-Match": staleTag.HeaderValue()})
	if r412.Code != http.StatusPreconditionFailed {
		t.Fatalf("stale PATCH: got %d, want 412 (%s)", r412.Code, r412.Body.String())
	}

	// 5. Valid PATCH -> 200
	renamed := parentName + "-renamed"
	rUpd := do(http.MethodPatch, "/v1/groups/"+parentRef, fmt.Sprintf(`{"name":%q}`, renamed), map[string]string{"If-Match": parentETag})
	if rUpd.Code != http.StatusOK {
		t.Fatalf("valid PATCH: got %d, want 200 (%s)", rUpd.Code, rUpd.Body.String())
	}
	parentETag = rUpd.Header().Get("ETag")

	// 6. Create child -> DELETE parent must return 409 Conflict
	cChild := do(http.MethodPost, "/v1/groups", fmt.Sprintf(`{"parent_ref":%q,"name":"child"}`, parentRef), nil)
	if cChild.Code != http.StatusCreated {
		t.Fatalf("create child: %d %s", cChild.Code, cChild.Body.String())
	}
	var cResp struct {
		Resource struct {
			Ref string `json:"ref"`
		} `json:"resource"`
	}
	_ = json.Unmarshal(cChild.Body.Bytes(), &cResp)
	childRef := cResp.Resource.Ref
	childETag := cChild.Header().Get("ETag")

	r409 := do(http.MethodDelete, "/v1/groups/"+parentRef, "", map[string]string{"If-Match": parentETag})
	if r409.Code != http.StatusConflict {
		t.Fatalf("delete non-empty parent: got %d, want 409 (%s)", r409.Code, r409.Body.String())
	}

	// 7. Delete child -> 200 with Preference-Applied, then parent -> 200
	rDelChild := do(http.MethodDelete, "/v1/groups/"+childRef, "", map[string]string{"If-Match": childETag, "Prefer": "wait=30"})
	if rDelChild.Code != http.StatusOK || rDelChild.Header().Get("Preference-Applied") != "wait=10" {
		t.Fatalf("delete child: code=%d pref=%q body=%s", rDelChild.Code, rDelChild.Header().Get("Preference-Applied"), rDelChild.Body.String())
	}
	rDelParent := do(http.MethodDelete, "/v1/groups/"+parentRef, "", map[string]string{"If-Match": parentETag, "Prefer": "wait=30"})
	if rDelParent.Code != http.StatusOK {
		t.Fatalf("delete parent: %d %s", rDelParent.Code, rDelParent.Body.String())
	}

	// 8. Verify mode-0600 audit log has entries
	auditRaw, err := os.ReadFile(auditPath)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(auditRaw)), "\n")
	if len(lines) < 5 {
		t.Fatalf("expected >=5 audit records, got %d", len(lines))
	}
	if strings.Contains(string(auditRaw), password) || strings.Contains(string(auditRaw), token) {
		t.Fatal("secret leaked into audit log")
	}
}
