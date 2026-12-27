package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func newClosurePeer(t *testing.T) *ktest.Peer {
	t.Helper()
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HostMoveRules.AddRule":
			_, _ = w.Write([]byte(`{"PxgRetVal":11}`))
		case "/api/v1.0/HostMoveRules.GetRule":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLHST_MR_ID":11,"KLHST_MR_DN":"r1"}}}`))
		case "/api/v1.0/HostMoveRules.UpdateRule", "/api/v1.0/HostMoveRules.UpdateRules":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/PackagesApi.GetPackageInfo2":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"nPackageId":7,"wstrName":"pkg"}}}`))
		case "/api/v1.0/PackagesApi.RenamePackage":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/ScanDiapasons.GetDiapasons":
			_, _ = w.Write([]byte(`{"PxgRetVal":"acc1"}`))
		case "/api/v1.0/ChunkAccessor.GetItemsCount":
			_, _ = w.Write([]byte(`{"PxgRetVal":0}`))
		case "/api/v1.0/ChunkAccessor.Release":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/ScanDiapasons.GetDiapason":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLDPNS_ID":3,"KLDPNS_DN":"range"}}}`))
		case "/api/v1.0/ScanDiapasons.UpdateDiapason":
			_, _ = w.Write([]byte(`{"PxgRetVal":true}`))
		case "/api/v1.0/SubnetMasks.CreateSubnet":
			_, _ = w.Write([]byte(`{"PxgRetVal":"lab"}`))
		case "/api/v1.0/NlaDefinedNetworks.AddNetwork":
			_, _ = w.Write([]byte(`{"PxgRetVal":9}`))
		case "/api/v1.0/HostsTags.ListTags.GetTags":
			_, _ = w.Write([]byte(`{"PxgRetVal":[{"type":"params","value":{"KLTAGS_ITEM_ID":"host-1","KLTAGS_TAGS":["a"]}}]}`))
		case "/api/v1.0/HostsTags.ListTags.SetTags":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HWInvStorage.ExportHWInvStorage2":
			_, _ = w.Write([]byte(`{"PxgRetVal":"async-1"}`))
		case "/api/v1.0/HWInvStorage.ExportHWInvStorageGetData":
			_, _ = w.Write([]byte(`{"pChunk":{"type":"binary","value":"aGk="},"nGotDataSize":2,"nDataSizeRest":0}`))
		case "/api/v1.0/HostGroup.FindHostsAsyncGetAccessor":
			_, _ = w.Write([]byte(`{"strAccessor":"acc-1"}`))
		case "/api/v1.0/ReportManager.CollectStatisticsAsyncGetData":
			_, _ = w.Write([]byte(`{"pResultData": {"type": "params", "value": {"ok": true}}}`))
		case "/api/v1.0/VapmControlApi.GetDownloadPatchDataChunk":
			_, _ = w.Write([]byte(`{"pChunk": {"type": "binary", "value": "aGk="}}`))
		case "/api/v1.0/AdHosts.GetChildOUs":
			_, _ = w.Write([]byte(`{"PxgRetVal":"acc2"}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	return peer
}

func newClosureHandler(t *testing.T, peer *ktest.Peer, allowWrite bool) *Handler {
	t.Helper()
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := adapter.CapabilityPolicyConfig{TargetGeneration: "gen-closure"}
	if allowWrite {
		cfg.AllowedImpacts = []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive}
	}
	policy, err := adapter.NewCapabilityPolicy(cfg)
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "gen-closure",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Authorize:        policy.Authorize,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })
	h, err := NewHandler(HandlerConfig{
		Client:      client,
		BearerToken: "test-token-value-123456",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func closureReq(t *testing.T, h *Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	r := httptest.NewRequest(method, path, &buf)
	r.Header.Set("Authorization", "Bearer test-token-value-123456")
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestGroupsClosureHTTPWritesAndPolicy(t *testing.T) {
	peer := newClosurePeer(t)

	// Read-only policy: writes are 403 before any KSC mutation call.
	ro := newClosureHandler(t, peer, false)
	w := closureReq(t, ro, http.MethodPost, "/v1/move-rules", map[string]any{"name": "r1", "group_id": 0, "options": 0, "query": "(x=1)"})
	if w.Code != http.StatusForbidden {
		t.Fatalf("read-only createMoveRule = %d, want 403 body=%s", w.Code, w.Body.String())
	}
	// Reads still work under read-only policy.
	w = closureReq(t, ro, http.MethodGet, "/v1/scan-ranges", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listScanRanges read-only = %d, want 200 body=%s", w.Code, w.Body.String())
	}

	// Write policy: create + preview + update with resolver.
	rw := newClosureHandler(t, peer, true)
	w = closureReq(t, rw, http.MethodPost, "/v1/move-rules", map[string]any{"name": "r1", "group_id": 0, "options": 0, "query": "(x=1)"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createMoveRule = %d, want 201 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPost, "/v1/move-rules/preview", map[string]any{"name": "r1", "group_id": 0, "options": 0, "query": "(x=1)"})
	if w.Code != http.StatusOK {
		t.Fatalf("previewCreateMoveRule = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	ref, err := rw.client.EncodeIntResourceRef(adapter.RefKindMoveRule, 11)
	if err != nil {
		t.Fatal(err)
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/move-rules/"+ref.String(), map[string]any{"name": "r2"})
	if w.Code != http.StatusOK {
		t.Fatalf("updateMoveRule = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	// Bulk update + preview.
	w = closureReq(t, rw, http.MethodPatch, "/v1/move-rules", map[string]any{"rules": []any{map[string]any{"id": 11, "name": "r2"}}})
	if w.Code != http.StatusOK {
		t.Fatalf("updateMoveRules = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/move-rules/preview", map[string]any{"rules": []any{map[string]any{"id": 11, "name": "r2"}}})
	if w.Code != http.StatusOK {
		t.Fatalf("previewUpdateMoveRules = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	// Package info2 + rename.
	pkgRef, err := rw.client.EncodeIntResourceRef(adapter.RefKindPackage, 7)
	if err != nil {
		t.Fatal(err)
	}
	w = closureReq(t, rw, http.MethodGet, "/v1/packages/"+pkgRef.String()+"/info2", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("getPackageInfo2 = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/packages/"+pkgRef.String()+"/rename", map[string]any{"new_name": "pkg2"})
	if w.Code != http.StatusOK {
		t.Fatalf("renamePackage = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/packages/"+pkgRef.String()+"/rename/preview", map[string]any{"new_name": "pkg2"})
	if w.Code != http.StatusOK {
		t.Fatalf("previewRenamePackage = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	// ListTags get/set + HWInv export start/read.
	w = closureReq(t, rw, http.MethodPost, "/v1/tags/list-tags", map[string]any{"list_id": "HostsTags", "string_ids": []any{"host-1"}})
	if w.Code != http.StatusOK {
		t.Fatalf("getTags = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/tags/list-tags", map[string]any{"list_id": "HostsTags", "items": []any{map[string]any{"string_id": "host-1", "tags": []any{"a"}}}})
	if w.Code != http.StatusOK {
		t.Fatalf("setTags = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPatch, "/v1/tags/list-tags/preview", map[string]any{"list_id": "HostsTags", "items": []any{map[string]any{"string_id": "host-1", "tags": []any{"a"}}}})
	if w.Code != http.StatusOK {
		t.Fatalf("previewSetTags = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPost, "/v1/inventory/hardware/export", map[string]any{"export_type": 0})
	if w.Code != http.StatusOK {
		t.Fatalf("exportHWInvStorage2 = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPost, "/v1/inventory/hardware/export/data", map[string]any{"async_id": "async-1", "max_bytes": 1024})
	if w.Code != http.StatusOK {
		t.Fatalf("exportHWInvStorageGetData = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	// Async-chain GetData reads.
	w = closureReq(t, rw, http.MethodPost, "/v1/devices/search-async/accessor", map[string]any{"request_id": "r-1"})
	if w.Code != http.StatusOK {
		t.Fatalf("findHostsAsyncGetAccessor = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPost, "/v1/reports/statistics/collect/data", map[string]any{"request_id": "r-1"})
	if w.Code != http.StatusOK {
		t.Fatalf("collectStatisticsAsyncGetData = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	w = closureReq(t, rw, http.MethodPost, "/v1/vapm/patches/download-chunk", map[string]any{"request_id": "r-1", "start_pos": 0, "max_size": 1024})
	if w.Code != http.StatusOK {
		t.Fatalf("getDownloadPatchDataChunk = %d, want 200 body=%s", w.Code, w.Body.String())
	}
	// Subnet create.
	w = closureReq(t, rw, http.MethodPost, "/v1/subnets", map[string]any{"cidr": "10.0.0.0/24", "name": "lab"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createSubnet = %d, want 201 body=%s", w.Code, w.Body.String())
	}
	// Network create.
	w = closureReq(t, rw, http.MethodPost, "/v1/networks", map[string]any{"name": "lab-net"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createNetwork = %d, want 201 body=%s", w.Code, w.Body.String())
	}
}
