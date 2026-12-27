package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestReviewRegressions(t *testing.T) {
	var (
		mu              sync.Mutex
		recordedMethods []string
		lastBody        map[string]map[string]any
	)
	lastBody = map[string]map[string]any{}

	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		mu.Lock()
		recordedMethods = append(recordedMethods, call.Method)
		var parsed map[string]any
		if len(call.Body) > 0 {
			_ = json.Unmarshal(call.Body, &parsed)
		}
		lastBody[call.Method] = parsed
		mu.Unlock()

		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s-reg")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/PolicyProfiles.GetProfile":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLPOL_PROF_NAME":"laptops"}}}`))
		case "/api/v1.0/PolicyProfiles.GetPriorities":
			_, _ = w.Write([]byte(`{"PxgRetVal":["laptops","servers"]}`))
		case "/api/v1.0/SecurityPolicy3.AddUserIntoSecurityGroup":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/PackagesApi.SS_Read":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"k":"v"}}}`))
		case "/api/v1.0/HstAccessControl.FindRoles":
			_, _ = w.Write([]byte(`{"strAccessor":"acc-roles","PxgRetVal":1}`))
		case "/api/v1.0/ChunkAccessor.GetItemsChunk":
			_, _ = w.Write([]byte(`{"pChunk":{"type":"params","value":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"id":1,"name":"Admin"}}]}}}`))
		case "/api/v1.0/ChunkAccessor.Release":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HstAccessControl.AddRole":
			_, _ = w.Write([]byte(`{"PxgRetVal":99}`))
		case "/api/v1.0/SecurityPolicy.AddUser":
			_, _ = w.Write([]byte(`{"PxgRetVal":101}`))
		case "/api/v1.0/FileCategorizer2.CreateCategory":
			_, _ = w.Write([]byte(`{"PxgRetVal":55}`))
		case "/api/v1.0/Gcm.UpdateGcmServerSettings":
			_, _ = w.Write([]byte(`{"PxgRetVal":true}`))
		case "/api/v1.0/HostGroup.GroupIdSuper":
			_, _ = w.Write([]byte(`{"PxgRetVal":0}`))
		case "/api/v1.0/HostGroup.GroupIdGroups":
			_, _ = w.Write([]byte(`{"PxgRetVal":0}`))
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			_, _ = w.Write([]byte(`{"PxgRetVal":1}`))
		case "/api/v1.0/HostGroup.FindGroups":
			_, _ = w.Write([]byte(`{"strAccessor":"acc-grps","PxgRetVal":0}`))
		case "/api/v1.0/HostGroup.GetGroupInfo":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"id":0,"name":"Managed devices"}}}`))
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			var req struct {
				ID int `json:"nGroupId"`
			}
			_ = json.Unmarshal(call.Body, &req)
			name := "Managed devices"
			if req.ID == 1 {
				name = "Unassigned devices"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgRetVal": map[string]any{
					"id":                req.ID,
					"parentId":          -1,
					"name":              name,
					"KLGRP_CHLDGRP_CNT": 0,
					"KLGRP_CHLDHST_CNT": 0,
				},
			})
		case "/api/v1.0/HostGroup.GetSubgroups":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/HstAccessControl.GetScVServerAcl":
			_, _ = w.Write([]byte(`{"pAclParams":{"type":"params","value":{"acl":[]}}}`))
		case "/api/v1.0/AdfsSso.GetSettings":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"enabled":false}}}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	roPolicy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-reg",
	})
	if err != nil {
		t.Fatal(err)
	}
	rwPolicy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-reg",
		AllowedImpacts: []adapter.Impact{
			adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive,
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	roClient, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-reg", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: roPolicy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = roClient.Close(context.Background()) }()

	rwClient, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-reg", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: rwPolicy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rwClient.Close(context.Background()) }()

	var (
		auditMu sync.Mutex
		audits  []adapter.AuditEvent
	)
	const token = "reg-token"
	roH, err := NewHandler(HandlerConfig{
		Client: roClient, BearerToken: token, MaxInFlight: 2, MaxQueue: 2, Policy: roPolicy,
	})
	if err != nil {
		t.Fatal(err)
	}
	rwH, err := NewHandler(HandlerConfig{
		Client: rwClient, BearerToken: token, MaxInFlight: 4, MaxQueue: 4, Policy: rwPolicy,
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

	do := func(h http.Handler, method, path, body, contentType string, extra map[string]string) *httptest.ResponseRecorder {
		var r *http.Request
		if body != "" {
			r = httptest.NewRequest(method, path, bytes.NewBufferString(body))
			if contentType != "" {
				r.Header.Set("Content-Type", contentType)
			}
		} else {
			r = httptest.NewRequest(method, path, nil)
		}
		r.Header.Set("Authorization", "Bearer "+token)
		for k, v := range extra {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}

	t.Run("multi-placeholder routing and specificity", func(t *testing.T) {
		polRef, err := rwClient.EncodeIntResourceRef(adapter.RefKindPolicy, 42)
		if err != nil {
			t.Fatal(err)
		}

		// Static /profiles/priorities must NOT be stolen by /profiles/{name}.
		prio := do(rwH, http.MethodGet, "/v1/policies/"+polRef.String()+"/profiles/priorities", "", "", nil)
		if prio.Code != http.StatusOK {
			t.Fatalf("GET priorities: got %d (%s)", prio.Code, prio.Body.String())
		}

		// Two-placeholder /profiles/{name} must match and extract name="laptops".
		prof := do(rwH, http.MethodGet, "/v1/policies/"+polRef.String()+"/profiles/laptops", "", "", nil)
		if prof.Code != http.StatusOK {
			t.Fatalf("GET profile: got %d (%s)", prof.Code, prof.Body.String())
		}
		mu.Lock()
		gotProf := lastBody["/api/v1.0/PolicyProfiles.GetProfile"]
		mu.Unlock()
		if gotProf["szwName"] != "laptops" {
			t.Fatalf("PolicyProfiles.GetProfile szwName = %v, want laptops", gotProf["szwName"])
		}

		// Two-placeholder /packages/{ref}/settings/{section} must match body-less GET and use path section.
		pkgRef, err := rwClient.EncodeIntResourceRef(adapter.RefKindPackage, 7)
		if err != nil {
			t.Fatal(err)
		}
		ss := do(rwH, http.MethodGet, "/v1/packages/"+pkgRef.String()+"/settings/MySection?storage_descr=s1&name=p1&version=1.0", "", "", nil)
		if ss.Code != http.StatusOK {
			t.Fatalf("GET package settings section: got %d (%s)", ss.Code, ss.Body.String())
		}
		mu.Lock()
		gotSS := lastBody["/api/v1.0/PackagesApi.SS_Read"]
		mu.Unlock()
		if gotSS["wstrSection"] != "MySection" {
			t.Fatalf("PackagesApi.SS_Read wstrSection = %v, want MySection", gotSS["wstrSection"])
		}

		// Two-placeholder security-group membership: 403 on read-only even with bad ref, 201 on rw.
		roSG := do(roH, http.MethodPost, "/v1/access/security-groups/badref/users/99", `{}`, "application/json", nil)
		if roSG.Code != http.StatusForbidden {
			t.Fatalf("read-only security-group add user: got %d, want 403 (%s)", roSG.Code, roSG.Body.String())
		}
		sgRef, err := rwClient.EncodeIntResourceRef(adapter.RefKindSecGroup, 12)
		if err != nil {
			t.Fatal(err)
		}
		rwSG := do(rwH, http.MethodPost, "/v1/access/security-groups/"+sgRef.String()+"/users/77", `{"check_current_user_ace":true}`, "application/json", nil)
		if rwSG.Code != http.StatusCreated {
			t.Fatalf("rw security-group add user: got %d, want 201 (%s)", rwSG.Code, rwSG.Body.String())
		}
		mu.Lock()
		gotSG := lastBody["/api/v1.0/SecurityPolicy3.AddUserIntoSecurityGroup"]
		mu.Unlock()
		if gotSG["lUserId"] != float64(77) || gotSG["lGrpId"] != float64(12) {
			t.Fatalf("AddUserIntoSecurityGroup body = %v, want lUserId=77 lGrpId=12", gotSG)
		}
	})

	t.Run("POST read routes accept JSON body without 422", func(t *testing.T) {
		rec := do(rwH, http.MethodPost, "/v1/access/roles/find", `{"filter":"","fields_to_return":["id","name"]}`, "application/json", nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /v1/access/roles/find: got %d, want 200 (%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("previously bypassed mutating routes enforce read-only 403 and emit audit on write", func(t *testing.T) {
		cases := []struct {
			path       string
			body       string
			wantStatus int
			wantOp     adapter.Operation
		}{
			{"/v1/access/roles", `{"role_data":{"name":"Ops"}}`, http.StatusCreated, adapter.OpHstAccessControlAddRole},
			{"/v1/access/users", `{"user":{"Name":"alice"}}`, http.StatusCreated, adapter.OpSecurityPolicyAddUser},
			{"/v1/app-control/categories/create_category", `{"pCategory":{"name":"Cat1"}}`, http.StatusOK, adapter.OpFileCategorizer2CreateCategory},
			{"/v1/server/gcm/update_gcm_server_settings", `{"pSettings":{"enabled":true}}`, http.StatusOK, adapter.OpGcmUpdateGcmServerSettings},
		}
		for _, tc := range cases {
			// Read-only must reject with 403 BEFORE body decode (even with text/plain).
			ro := do(roH, http.MethodPost, tc.path, "not-json", "text/plain", nil)
			if ro.Code != http.StatusForbidden {
				t.Fatalf("read-only POST %s: got %d, want 403 (%s)", tc.path, ro.Code, ro.Body.String())
			}
			// Authorized must succeed (NOT 422) and emit audit event.
			auditMu.Lock()
			before := len(audits)
			auditMu.Unlock()
			rw := do(rwH, http.MethodPost, tc.path, tc.body, "application/json", nil)
			if rw.Code != tc.wantStatus {
				t.Fatalf("rw POST %s: got %d, want %d (%s)", tc.path, rw.Code, tc.wantStatus, rw.Body.String())
			}
			auditMu.Lock()
			after := len(audits)
			var last adapter.AuditEvent
			if after > before {
				last = audits[after-1]
			}
			auditMu.Unlock()
			if after <= before || last.OperationID != tc.wantOp {
				t.Fatalf("POST %s audit missing/wrong: before=%d after=%d last=%+v", tc.path, before, after, last)
			}
		}
	})

	t.Run("GET routes work without body using path and query params", func(t *testing.T) {
		rootsRec := do(rwH, http.MethodGet, "/v1/groups/roots", "", "", nil)
		if rootsRec.Code != http.StatusOK {
			t.Fatalf("GET /v1/groups/roots: got %d (%s)", rootsRec.Code, rootsRec.Body.String())
		}
		var roots struct {
			Items []struct {
				Ref string `json:"ref"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rootsRec.Body.Bytes(), &roots); err != nil || len(roots.Items) == 0 {
			t.Fatalf("decode roots: err=%v body=%s", err, rootsRec.Body.String())
		}
		grpRef := roots.Items[0].Ref
		if rec := do(rwH, http.MethodGet, "/v1/groups/"+grpRef+"/info", "", "", nil); rec.Code != http.StatusOK {
			t.Fatalf("GET group info: got %d (%s)", rec.Code, rec.Body.String())
		}
		if rec := do(rwH, http.MethodGet, "/v1/groups/"+grpRef+"/subgroups", "", "", nil); rec.Code != http.StatusOK {
			t.Fatalf("GET subgroups: got %d (%s)", rec.Code, rec.Body.String())
		}
		if rec := do(rwH, http.MethodGet, "/v1/access/acl/vserver?vserver_id=5", "", "", nil); rec.Code != http.StatusOK {
			t.Fatalf("GET vserver acl: got %d (%s)", rec.Code, rec.Body.String())
		}
		if rec := do(rwH, http.MethodGet, "/v1/access/acl/vserver?vserver_id=bad", "", "", nil); rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("GET vserver acl bad int: got %d, want 422 (%s)", rec.Code, rec.Body.String())
		}
		if rec := do(rwH, http.MethodGet, "/v1/server/sso/adfs/get_settings?scope=default", "", "", nil); rec.Code != http.StatusOK {
			t.Fatalf("GET adfs settings: got %d (%s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("core writes enforce control-headers 400 then policy 403 before body decode", func(t *testing.T) {
		// Policy 403 before 415/400 on read-only handler for all 4 core write endpoints.
		for _, req := range []struct {
			method string
			path   string
		}{
			{http.MethodPost, "/v1/groups"},
			{http.MethodPatch, "/v1/groups/grp_c_1_bad"},
			{http.MethodPost, "/v1/devices/move"},
			{http.MethodPatch, "/v1/devices/dev_1_bad"},
		} {
			rec := do(roH, req.method, req.path, "not-json", "text/plain", nil)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("read-only %s %s with text/plain: got %d, want 403 (%s)", req.method, req.path, rec.Code, rec.Body.String())
			}
		}
		// Control header error still returns 400 before policy/body decode.
		badHdr := do(roH, http.MethodPost, "/v1/groups", "not-json", "text/plain", map[string]string{"If-Match": `"fp1:abc"`})
		if badHdr.Code != http.StatusBadRequest {
			t.Fatalf("POST /v1/groups with unsupported If-Match: got %d, want 400 (%s)", badHdr.Code, badHdr.Body.String())
		}
	})
}
