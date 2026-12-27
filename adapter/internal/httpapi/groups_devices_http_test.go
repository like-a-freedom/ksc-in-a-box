package httpapi

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func newW1FakeKSC(t *testing.T) (*httptest.Server, *sync.Mutex, map[int]string) {
	t.Helper()
	var mu sync.Mutex
	groups := map[int]string{0: "Managed devices", 1: "Unassigned devices"}
	children := map[int]int{}
	nextID := 10
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			_, _ = w.Write([]byte(`{"PxgRetVal":"sess-w1"}`))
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
			chCnt := children[body.ID]
			mu.Unlock()
			if !ok {
				_, _ = w.Write([]byte(`{"PxgError":{"code":1186,"subcode":0,"module":"KLSTD"}}`))
				return
			}
			parent := -1
			if body.ID >= 10 {
				parent = 0
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgRetVal": map[string]any{
					"id":                body.ID,
					"parentId":          parent,
					"name":              name,
					"KLGRP_CHLDGRP_CNT": chCnt,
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
			if body.Info.Name == "NonEmptyParent" {
				children[id] = 1
			}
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
			_, _ = w.Write([]byte(`{"strActionGuid":"act-w1"}`))
		case "/api/v1.0/AsyncActionStateChecker.CheckActionState":
			mu.Lock()
			delete(groups, 10)
			mu.Unlock()
			_, _ = w.Write([]byte(`{"bFinalized":true,"bSuccededFinalized":true,"lStateCode":1,"pStateData":null,"lNextCheckDelay":0}`))
		case "/api/v1.0/HostGroup.GetHostInfo":
			var body struct {
				Host string `json:"strHostName"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			gid := 0
			if body.Host == "unassigned-host" {
				gid = 1
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgRetVal": map[string]any{
					"KLHST_WKS_HOSTNAME": body.Host,
					"KLHST_INSTANCEID":   "inst-1",
					"KLHST_WKS_GROUPID":  gid,
					"KLVSRV_ID":          0,
					"KLHST_WKS_DN":       "Host " + body.Host,
				},
			})
		case "/api/v1.0/HostGroup.UpdateHost", "/api/v1.0/HostGroup.MoveHostsToGroup", "/api/v1.0/HostGroup.RemoveHosts", "/api/v1.0/WolSender.SendWolSignal":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HostGroup.FindHosts":
			_, _ = w.Write([]byte(`{"PxgRetVal":0,"strAccessor":"acc-empty"}`))
		case "/api/v1.0/ChunkAccessor.Release":
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &mu, groups
}

func TestGroupsHTTPPrecedenceMatrixAndCRUD(t *testing.T) {
	srv, _, _ := newW1FakeKSC(t)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	key, _ := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))

	// 1. Default read-only handler: 403 must fire BEFORE 428 and MAC verification.
	roPolicy, _ := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  "gen-1",
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactUpdate, adapter.ImpactDestructive},
	})
	roClient, err := adapter.NewClient(adapter.Config{
		Endpoint:         srv.URL,
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
		Authorize:        roPolicy.Authorize,
		Limits:           adapter.Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = roClient.Close(context.Background()) }()
	roHandler, err := NewHandler(HandlerConfig{
		Client:      roClient,
		BearerToken: bearerCanary,
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      roPolicy,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Bad MAC + missing If-Match on read-only handler -> MUST be 403 (not 404 or 428).
	req := httptest.NewRequest(http.MethodDelete, "/v1/groups/grp_c_1_badmac", nil)
	req.Header.Set("Authorization", "Bearer "+bearerCanary)
	rec := httptest.NewRecorder()
	roHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("read-only DELETE bad MAC without If-Match: got %d, want 403 (%s)", rec.Code, rec.Body.String())
	}

	// 2. Write-enabled handler with audit capture.
	rwPolicy, _ := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  "gen-1",
		AllowedImpacts:    []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactDestructive, adapter.ImpactExecute},
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactUpdate, adapter.ImpactDestructive},
	})
	var auditMu sync.Mutex
	var audits []adapter.AuditEvent
	rwClient, err := adapter.NewClient(adapter.Config{
		Endpoint:         srv.URL,
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
		Authorize:        rwPolicy.Authorize,
		Limits:           adapter.Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rwClient.Close(context.Background()) }()
	rwHandler, err := NewHandler(HandlerConfig{
		Client:             rwClient,
		BearerToken:        bearerCanary,
		MaxInFlight:        4,
		MaxQueue:           4,
		Policy:             rwPolicy,
		AsyncActionMaxWait: 10 * time.Second,
		AuditSink: func(_ context.Context, ev adapter.AuditEvent) error {
			auditMu.Lock()
			audits = append(audits, ev.Clone())
			auditMu.Unlock()
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	rootsRec := perform(rwHandler, http.MethodGet, "/v1/groups/roots", bearerCanary)
	if rootsRec.Code != http.StatusOK {
		t.Fatalf("GET roots: %d %s", rootsRec.Code, rootsRec.Body.String())
	}
	var rootsPayload struct {
		Items []struct {
			Ref  string `json:"ref"`
			Role string `json:"role"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rootsRec.Body.Bytes(), &rootsPayload)
	managedRef := rootsPayload.Items[0].Ref

	// Idempotency-Key -> 400
	idemReq := httptest.NewRequest(http.MethodPost, "/v1/groups", strings.NewReader(`{"parent_ref":"`+managedRef+`","name":"X"}`))
	idemReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	idemReq.Header.Set("Content-Type", "application/json")
	idemReq.Header.Set("Idempotency-Key", "abc")
	idemRec := httptest.NewRecorder()
	rwHandler.ServeHTTP(idemRec, idemReq)
	if idemRec.Code != http.StatusBadRequest {
		t.Fatalf("Idempotency-Key: got %d, want 400", idemRec.Code)
	}

	// Preview create -> 200 without creating.
	prevBody := `{"parent_ref":"` + managedRef + `","name":"LabOne"}`
	prevReq := httptest.NewRequest(http.MethodPost, "/v1/groups/preview", strings.NewReader(prevBody))
	prevReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	prevReq.Header.Set("Content-Type", "application/json")
	prevRec := httptest.NewRecorder()
	rwHandler.ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusOK || !strings.Contains(prevRec.Body.String(), `"would_be_allowed":true`) {
		t.Fatalf("preview create: %d %s", prevRec.Code, prevRec.Body.String())
	}

	// Create -> 201 with strong fp1 ETag.
	createReq := httptest.NewRequest(http.MethodPost, "/v1/groups", bytes.NewBufferString(prevBody))
	createReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	rwHandler.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("POST /v1/groups: %d %s", createRec.Code, createRec.Body.String())
	}
	etag := createRec.Header().Get("ETag")
	if !strings.HasPrefix(etag, `"fp1:`) {
		t.Fatalf("missing fp1 ETag on create: %q", etag)
	}
	var created struct {
		Resource struct {
			Ref  string `json:"ref"`
			Name string `json:"name"`
		} `json:"resource"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	// Missing If-Match on PATCH -> 428.
	p428 := httptest.NewRequest(http.MethodPatch, "/v1/groups/"+created.Resource.Ref, strings.NewReader(`{"name":"Renamed"}`))
	p428.Header.Set("Authorization", "Bearer "+bearerCanary)
	p428.Header.Set("Content-Type", "application/json")
	r428 := httptest.NewRecorder()
	rwHandler.ServeHTTP(r428, p428)
	if r428.Code != http.StatusPreconditionRequired {
		t.Fatalf("PATCH without If-Match: got %d, want 428 (%s)", r428.Code, r428.Body.String())
	}

	// Bad MAC with If-Match -> 404.
	p404 := httptest.NewRequest(http.MethodPatch, "/v1/groups/grp_c_1_badmac", strings.NewReader(`{"name":"Renamed"}`))
	p404.Header.Set("Authorization", "Bearer "+bearerCanary)
	p404.Header.Set("Content-Type", "application/json")
	p404.Header.Set("If-Match", etag)
	r404 := httptest.NewRecorder()
	rwHandler.ServeHTTP(r404, p404)
	if r404.Code != http.StatusNotFound {
		t.Fatalf("PATCH bad MAC: got %d, want 404 (%s)", r404.Code, r404.Body.String())
	}

	// Stale If-Match -> 412.
	staleTag, _ := adapter.GroupFingerprintETag(0, "OldName")
	p412 := httptest.NewRequest(http.MethodPatch, "/v1/groups/"+created.Resource.Ref, strings.NewReader(`{"name":"Renamed"}`))
	p412.Header.Set("Authorization", "Bearer "+bearerCanary)
	p412.Header.Set("Content-Type", "application/json")
	p412.Header.Set("If-Match", staleTag.HeaderValue())
	r412 := httptest.NewRecorder()
	rwHandler.ServeHTTP(r412, p412)
	if r412.Code != http.StatusPreconditionFailed {
		t.Fatalf("PATCH stale If-Match: got %d, want 412 (%s)", r412.Code, r412.Body.String())
	}

	// Valid PATCH -> 200.
	pOK := httptest.NewRequest(http.MethodPatch, "/v1/groups/"+created.Resource.Ref, strings.NewReader(`{"name":"Renamed"}`))
	pOK.Header.Set("Authorization", "Bearer "+bearerCanary)
	pOK.Header.Set("Content-Type", "application/json")
	pOK.Header.Set("If-Match", etag)
	rOK := httptest.NewRecorder()
	rwHandler.ServeHTTP(rOK, pOK)
	if rOK.Code != http.StatusOK {
		t.Fatalf("PATCH valid: got %d, want 200 (%s)", rOK.Code, rOK.Body.String())
	}
	newETag := rOK.Header().Get("ETag")

	// DELETE with Prefer: wait=60 -> Preference-Applied capped to wait=10, 200.
	dReq := httptest.NewRequest(http.MethodDelete, "/v1/groups/"+created.Resource.Ref, nil)
	dReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	dReq.Header.Set("If-Match", newETag)
	dReq.Header.Set("Prefer", "wait=60")
	dRec := httptest.NewRecorder()
	rwHandler.ServeHTTP(dRec, dReq)
	if dRec.Code != http.StatusOK || dRec.Header().Get("Preference-Applied") != "wait=10" {
		t.Fatalf("DELETE valid: code=%d pref=%q body=%s", dRec.Code, dRec.Header().Get("Preference-Applied"), dRec.Body.String())
	}

	// Create non-empty group -> DELETE must return 409 Conflict.
	neReq := httptest.NewRequest(http.MethodPost, "/v1/groups", strings.NewReader(`{"parent_ref":"`+managedRef+`","name":"NonEmptyParent"}`))
	neReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	neReq.Header.Set("Content-Type", "application/json")
	neRec := httptest.NewRecorder()
	rwHandler.ServeHTTP(neRec, neReq)
	var neCreated struct {
		Resource struct {
			Ref string `json:"ref"`
		} `json:"resource"`
	}
	_ = json.Unmarshal(neRec.Body.Bytes(), &neCreated)
	d409 := httptest.NewRequest(http.MethodDelete, "/v1/groups/"+neCreated.Resource.Ref, nil)
	d409.Header.Set("Authorization", "Bearer "+bearerCanary)
	d409.Header.Set("If-Match", neRec.Header().Get("ETag"))
	r409 := httptest.NewRecorder()
	rwHandler.ServeHTTP(r409, d409)
	if r409.Code != http.StatusConflict {
		t.Fatalf("DELETE non-empty: got %d, want 409 (%s)", r409.Code, r409.Body.String())
	}

	auditMu.Lock()
	gotAudits := len(audits)
	auditMu.Unlock()
	if gotAudits < 6 {
		t.Fatalf("expected audit events for all write attempts, got %d", gotAudits)
	}
}

func TestGroupsHTTPDeviceMatrixAndRedactionCanary(t *testing.T) {
	srv, _, _ := newW1FakeKSC(t)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	key, _ := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))

	rwPolicy, _ := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  "gen-1",
		AllowedImpacts:    []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactDestructive, adapter.ImpactExecute},
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactUpdate, adapter.ImpactDestructive},
	})
	rwClient, err := adapter.NewClient(adapter.Config{
		Endpoint:         srv.URL,
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
		Authorize:        rwPolicy.Authorize,
		Limits:           adapter.Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rwClient.Close(context.Background()) }()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	h, err := NewHandler(HandlerConfig{
		Client:      rwClient,
		BearerToken: bearerCanary,
		MaxInFlight: 4,
		MaxQueue:    4,
		Policy:      rwPolicy,
		Logger:      logger,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Weak If-Match and bad Prefer must fail with 400.
	rootsRec := perform(h, http.MethodGet, "/v1/groups/roots", bearerCanary)
	var rootsPayload struct {
		Items []struct {
			Ref string `json:"ref"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rootsRec.Body.Bytes(), &rootsPayload)
	managedRef := rootsPayload.Items[0].Ref

	badIfMatch := httptest.NewRequest(http.MethodPatch, "/v1/groups/grp_c_1_bad", strings.NewReader(`{"name":"X"}`))
	badIfMatch.Header.Set("Authorization", "Bearer "+bearerCanary)
	badIfMatch.Header.Set("Content-Type", "application/json")
	badIfMatch.Header.Set("If-Match", `W/"weak"`)
	rec400 := httptest.NewRecorder()
	h.ServeHTTP(rec400, badIfMatch)
	if rec400.Code != http.StatusBadRequest {
		t.Fatalf("weak If-Match: got %d, want 400 (%s)", rec400.Code, rec400.Body.String())
	}

	badPrefer := httptest.NewRequest(http.MethodDelete, "/v1/groups/grp_c_1_bad", nil)
	badPrefer.Header.Set("Authorization", "Bearer "+bearerCanary)
	badPrefer.Header.Set("Prefer", "wait=notanumber")
	recPref := httptest.NewRecorder()
	h.ServeHTTP(recPref, badPrefer)
	if recPref.Code != http.StatusBadRequest {
		t.Fatalf("invalid Prefer: got %d, want 400 (%s)", recPref.Code, recPref.Body.String())
	}

	// Synthesize valid DeviceRefs for managed and unassigned hosts via Fingerprint test helper.
	managedDevRef := makeSignedTestDeviceRef(t, key, "gen-1", "managed-host", "inst-1")
	unassignedDevRef := makeSignedTestDeviceRef(t, key, "gen-1", "unassigned-host", "inst-1")

	managedTag, _ := rwClient.Devices().Fingerprint(context.Background(), managedDevRef)
	unassignedTag, _ := rwClient.Devices().Fingerprint(context.Background(), unassignedDevRef)

	// Deleting a Managed host MUST fail with 409 Conflict.
	delManaged := httptest.NewRequest(http.MethodDelete, "/v1/devices/"+managedDevRef.String(), nil)
	delManaged.Header.Set("Authorization", "Bearer "+bearerCanary)
	delManaged.Header.Set("If-Match", managedTag.HeaderValue())
	delManagedRec := httptest.NewRecorder()
	h.ServeHTTP(delManagedRec, delManaged)
	if delManagedRec.Code != http.StatusConflict {
		t.Fatalf("delete managed host: got %d, want 409 (%s)", delManagedRec.Code, delManagedRec.Body.String())
	}

	// Deleting an Unassigned host with matching real group-1 fp1 ETag succeeds.
	delUnassigned := httptest.NewRequest(http.MethodDelete, "/v1/devices/"+unassignedDevRef.String(), nil)
	delUnassigned.Header.Set("Authorization", "Bearer "+bearerCanary)
	delUnassigned.Header.Set("If-Match", unassignedTag.HeaderValue())
	delUnassignedRec := httptest.NewRecorder()
	h.ServeHTTP(delUnassignedRec, delUnassigned)
	if delUnassignedRec.Code != http.StatusOK {
		t.Fatalf("delete unassigned host: got %d, want 200 (%s)", delUnassignedRec.Code, delUnassignedRec.Body.String())
	}

	// Update device display name with real group-0 fp1 ETag succeeds.
	updDev := httptest.NewRequest(http.MethodPatch, "/v1/devices/"+managedDevRef.String(), strings.NewReader(`{"display_name":"NewName"}`))
	updDev.Header.Set("Authorization", "Bearer "+bearerCanary)
	updDev.Header.Set("Content-Type", "application/json")
	updDev.Header.Set("If-Match", managedTag.HeaderValue())
	updDevRec := httptest.NewRecorder()
	h.ServeHTTP(updDevRec, updDev)
	if updDevRec.Code != http.StatusOK {
		t.Fatalf("patch managed host: got %d, want 200 (%s)", updDevRec.Code, updDevRec.Body.String())
	}

	// Bulk move with stale expected_etags -> 412; with matching etag -> 200.
	staleMove := `{"target_group_ref":"` + managedRef + `","device_refs":["` + managedDevRef.String() + `"],"expected_etags":{"` + managedDevRef.String() + `":"` + strings.ReplaceAll(unassignedTag.HeaderValue(), `"`, `\"`) + `"}}`
	mStale := httptest.NewRequest(http.MethodPost, "/v1/devices/move", strings.NewReader(staleMove))
	mStale.Header.Set("Authorization", "Bearer "+bearerCanary)
	mStale.Header.Set("Content-Type", "application/json")
	mStaleRec := httptest.NewRecorder()
	h.ServeHTTP(mStaleRec, mStale)
	if mStaleRec.Code != http.StatusPreconditionFailed {
		t.Fatalf("move stale expected_etags: got %d, want 412 (%s)", mStaleRec.Code, mStaleRec.Body.String())
	}

	okMove := `{"target_group_ref":"` + managedRef + `","device_refs":["` + managedDevRef.String() + `"],"expected_etags":{"` + managedDevRef.String() + `":"` + strings.ReplaceAll(managedTag.HeaderValue(), `"`, `\"`) + `"}}`
	mOK := httptest.NewRequest(http.MethodPost, "/v1/devices/move", strings.NewReader(okMove))
	mOK.Header.Set("Authorization", "Bearer "+bearerCanary)
	mOK.Header.Set("Content-Type", "application/json")
	mOKRec := httptest.NewRecorder()
	h.ServeHTTP(mOKRec, mOK)
	if mOKRec.Code != http.StatusOK {
		t.Fatalf("move valid: got %d, want 200 (%s)", mOKRec.Code, mOKRec.Body.String())
	}

	// Wake-on-LAN -> 202 Accepted.
	wolReq := httptest.NewRequest(http.MethodPost, "/v1/devices/"+managedDevRef.String()+"/wol", nil)
	wolReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	wolRec := httptest.NewRecorder()
	h.ServeHTTP(wolRec, wolReq)
	if wolRec.Code != http.StatusAccepted {
		t.Fatalf("WOL: got %d, want 202 (%s)", wolRec.Code, wolRec.Body.String())
	}

	// Operational stderr log canary: zero refs, zero bearer tokens, zero hostnames.
	logs := logBuf.String()
	for _, secret := range []string{bearerCanary, "grp_1_", "grp_c_1_", "dev_1_", "managed-host", "unassigned-host", "inst-1"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("redaction canary %q leaked into operational stderr logs:\n%s", secret, logs)
		}
	}
}

func makeSignedTestDeviceRef(t *testing.T, key adapter.ReferenceKey, gen, host, inst string) adapter.DeviceRef {
	t.Helper()
	// Derive via kscapi SearchHosts fake? Easier: use existing package helper or test peer.
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			_, _ = w.Write([]byte(`{"PxgRetVal":"sess-ref"}`))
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
			name := "Managed"
			if body.ID == 1 {
				name = "Unassigned"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"PxgRetVal": map[string]any{"id": body.ID, "name": name, "KLGRP_CHLDGRP_CNT": 0, "KLGRP_CHLDHST_CNT": 1}})
		case "/api/v1.0/HostGroup.FindHosts":
			_, _ = w.Write([]byte(`{"PxgRetVal":1,"strAccessor":"acc-1"}`))
		case "/api/v1.0/ChunkAccessor.GetItemsChunk":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgRetVal": 1,
				"pChunk": map[string]any{
					"KLCSP_ITERATOR_ARRAY": []map[string]any{{
						"type": "params",
						"value": map[string]any{
							"KLHST_WKS_HOSTNAME": host,
							"KLHST_INSTANCEID":   inst,
							"KLHST_WKS_GROUPID":  0,
							"KLVSRV_ID":          0,
							"KLHST_WKS_DN":       "Host " + host,
						},
					}},
				},
			})
		case "/api/v1.0/ChunkAccessor.Release":
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	cl, err := adapter.NewClient(adapter.Config{
		Endpoint:         srv.URL,
		TargetGeneration: gen,
		ReferenceKey:     key,
		RootCAs:          pool,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
		Limits:           adapter.Limits{Timeout: 5 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cl.Close(context.Background()) }()
	roots, err := cl.Groups().Roots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	page, err := cl.Devices().Search(context.Background(), adapter.DeviceQuery{Group: roots.Items[0].Ref, Limit: 1})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("search for test ref: err=%v len=%d", err, len(page.Items))
	}
	return *page.Items[0].Ref
}
