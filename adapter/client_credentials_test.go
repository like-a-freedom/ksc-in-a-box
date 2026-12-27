package kscapiadapter

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGroupChildRefRoundTripAndRejection(t *testing.T) {
	key, err := NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	ref, err := encodeGroupChildRef(key, "gen-1", 42)
	if err != nil {
		t.Fatalf("encodeGroupChildRef: %v", err)
	}
	if !strings.HasPrefix(ref.String(), "grp_c_1_") || !ref.IsChild() {
		t.Fatalf("unexpected child ref: %q", ref.String())
	}
	parsed, err := ParseGroupRef(ref.String())
	if err != nil {
		t.Fatalf("ParseGroupRef: %v", err)
	}
	if !parsed.IsChild() || parsed.String() != ref.String() {
		t.Fatalf("parsed mismatch: %+v", parsed)
	}
	_, id, isChild, err := decodeGroupRef(key, "gen-1", parsed)
	if err != nil || !isChild || id != 42 {
		t.Fatalf("decodeGroupRef = (%d, %v, %v), want (42, true, nil)", id, isChild, err)
	}
	// Wrong generation must fail as not_found (constant-time MAC failure).
	if _, _, _, err := decodeGroupRef(key, "gen-2", parsed); err == nil {
		t.Fatal("expected wrong generation to fail")
	}
	// Non-positive or non-canonical IDs fail syntax check.
	if _, err := encodeGroupChildRef(key, "gen-1", 0); err == nil {
		t.Fatal("expected id=0 rejection")
	}
}

func TestGroupsClientDefaultReadOnlyAndAsyncGateIsolation(t *testing.T) {
	var started atomic.Int32
	var releaseDelete = make(chan struct{})
	var mu sync.Mutex
	var groups = map[int]string{0: "Managed devices", 1: "Unassigned devices", 10: "Lab"}
	var nextID = 11

	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			_, _ = w.Write([]byte(`{"PxgRetVal":"sess-1"}`))
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HostGroup.GroupIdGroups":
			_, _ = w.Write([]byte(`{"PxgRetVal":0}`))
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			_, _ = w.Write([]byte(`{"PxgRetVal":1}`))
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			var body struct {
				ID int `json:"nGroupId"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			name, ok := groups[body.ID]
			mu.Unlock()
			if !ok {
				_, _ = w.Write([]byte(`{"PxgError":{"code":1186,"subcode":0,"module":"KLSTD"}}`))
				return
			}
			parent := -1
			if body.ID == 10 || body.ID >= 11 {
				parent = 0
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgRetVal": map[string]any{
					"id":                body.ID,
					"parentId":          parent,
					"name":              name,
					"KLGRP_CHLDGRP_CNT": 0,
					"KLGRP_CHLDHST_CNT": 0,
				},
			})
		case "/api/v1.0/HostGroup.AddGroup":
			var body struct {
				Info struct {
					Name     string `json:"name"`
					ParentID int    `json:"parentId"`
				} `json:"pInfo"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			id := nextID
			nextID++
			groups[id] = body.Info.Name
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"PxgRetVal": id})
		case "/api/v1.0/HostGroup.UpdateGroup":
			var body struct {
				ID   int `json:"nGroup"`
				Info struct {
					Name string `json:"name"`
				} `json:"pInfo"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			groups[body.ID] = body.Info.Name
			mu.Unlock()
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HostGroup.RemoveGroup":
			_, _ = w.Write([]byte(`{"strActionGuid":"act-1"}`))
		case "/api/v1.0/AsyncActionStateChecker.CheckActionState":
			started.Add(1)
			<-releaseDelete
			mu.Lock()
			delete(groups, 11)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"bFinalized":true,"bSuccededFinalized":true,"lStateCode":1,"pStateData":null,"lNextCheckDelay":0}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	key, _ := NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))

	// 1. Default read-only policy denies CreateGroup before hitting KSC.
	roPolicy, err := NewCapabilityPolicy(CapabilityPolicyConfig{TargetGeneration: "gen-1"})
	if err != nil {
		t.Fatal(err)
	}
	roClient, err := NewClient(Config{
		Endpoint:         srv.URL,
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (Credentials, error) { return PasswordCredentials("u", "p"), nil },
		Authorize:        roPolicy.Authorize,
		Limits:           Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = roClient.Close(context.Background()) }()

	roots, err := roClient.Groups().Roots(context.Background())
	if err != nil || len(roots.Items) != 2 {
		t.Fatalf("Roots failed: %v (len=%d)", err, len(roots.Items))
	}
	if _, err := roClient.Groups().Create(context.Background(), CreateGroupInput{ParentRef: roots.Items[0].Ref, Name: "ShouldFail"}); err == nil {
		t.Fatal("expected read-only policy to reject CreateGroup")
	} else {
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.Code != ErrForbidden {
			t.Fatalf("got error %v, want ErrForbidden", err)
		}
	}

	// 2. Write-enabled policy with AuditSink executes CRUD and isolates asyncGate.
	var audits []AuditEvent
	var auditMu sync.Mutex
	rwPolicy, err := NewCapabilityPolicy(CapabilityPolicyConfig{
		TargetGeneration:  "gen-1",
		AllowedImpacts:    []Impact{ImpactRead, ImpactUpdate, ImpactDestructive, ImpactExecute},
		RequireIfMatchFor: []Impact{ImpactUpdate, ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	rwClient, err := NewClient(Config{
		Endpoint:         srv.URL,
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (Credentials, error) { return PasswordCredentials("u", "p"), nil },
		Authorize:        rwPolicy.Authorize,
		AuditSink: func(_ context.Context, ev AuditEvent) error {
			auditMu.Lock()
			audits = append(audits, ev.Clone())
			auditMu.Unlock()
			return nil
		},
		Limits: Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rwClient.Close(context.Background()) }()

	created, err := rwClient.Groups().Create(context.Background(), CreateGroupInput{ParentRef: roots.Items[0].Ref, Name: "Alpha"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Outcome != OutcomeSucceeded || created.Resource == nil || created.Resource.Name != "Alpha" || !strings.HasPrefix(created.ETag, `"fp1:`) {
		t.Fatalf("unexpected create outcome: %+v", created)
	}

	// Stale ETag must return ErrPreconditionFailed.
	staleTag, err := GroupFingerprintETag(0, "Stale")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rwClient.Groups().Update(context.Background(), created.Resource.Ref, UpdateGroupInput{Name: "Beta"}, WriteOptions{IfMatch: staleTag}); err == nil {
		t.Fatal("expected stale If-Match rejection")
	} else {
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.Code != ErrPreconditionFailed {
			t.Fatalf("got %v, want ErrPreconditionFailed", err)
		}
	}

	createdTag, err := ParseStrongETag(created.ETag)
	if err != nil {
		t.Fatalf("ParseStrongETag(created): %v", err)
	}
	updated, err := rwClient.Groups().Update(context.Background(), created.Resource.Ref, UpdateGroupInput{Name: "Beta"}, WriteOptions{IfMatch: createdTag})
	if err != nil || updated.Resource == nil || updated.Resource.Name != "Beta" {
		t.Fatalf("Update failed: %+v err=%v", updated, err)
	}

	// Run Delete on asyncGate while calling Roots on ordinary gate concurrently.
	updatedTag, err := ParseStrongETag(updated.ETag)
	if err != nil {
		t.Fatalf("ParseStrongETag(updated): %v", err)
	}
	delErrCh := make(chan error, 1)
	go func() {
		_, err := rwClient.Groups().Delete(context.Background(), updated.Resource.Ref, WriteOptions{IfMatch: updatedTag, MaxWait: 5 * time.Second})
		delErrCh <- err
	}()
	for started.Load() == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := rwClient.Groups().Roots(context.Background()); err != nil {
		t.Fatalf("Roots blocked during async Delete: %v", err)
	}
	close(releaseDelete)
	if err := <-delErrCh; err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	auditMu.Lock()
	gotAudits := len(audits)
	auditMu.Unlock()
	if gotAudits < 3 {
		t.Fatalf("expected audit events for create/update/delete, got %d", gotAudits)
	}
}
