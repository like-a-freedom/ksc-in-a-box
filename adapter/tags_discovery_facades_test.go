package kscapiadapter

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestGroupsExtDescriptorsValidAndUnique(t *testing.T) {
	seen := map[Operation]bool{}
	seenOAPI := map[string]bool{}
	for _, d := range AllDescriptors() {
		if err := d.Validate(); err != nil {
			t.Fatalf("invalid descriptor %s: %v", d.ID, err)
		}
		if seen[d.ID] {
			t.Fatalf("duplicate descriptor ID %s", d.ID)
		}
		if seenOAPI[d.OpenAPIOperationID] {
			t.Fatalf("duplicate OpenAPIOperationID %s", d.OpenAPIOperationID)
		}
		seen[d.ID] = true
		seenOAPI[d.OpenAPIOperationID] = true
	}
}

func TestGroupsExtTagsSafetyGuardAndDefaultReadOnly(t *testing.T) {
	var hostTagsCalled atomic.Bool
	writeJSONResp := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			writeJSONResp(w, map[string]any{})
		case "/api/v1.0/HostGroup.GetHostInfo":
			writeJSONResp(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1186, "subcode": 0, "message": "missing"}})
		case "/api/v1.0/HostTagsApi.GetHostTags":
			hostTagsCalled.Store(true)
			writeJSONResp(w, map[string]any{"PxgRetVal": []any{}})
		case "/api/v1.0/HostsTags.ListTags.GetAllTags":
			writeJSONResp(w, map[string]any{"PxgRetVal": []string{"lab"}})
		default:
			t.Errorf("unexpected KSC call: %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	roPolicy, err := NewCapabilityPolicy(CapabilityPolicyConfig{TargetGeneration: "gen-w1ext"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "gen-w1ext",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Authorize:        roPolicy.Authorize,
		Credentials: func(context.Context) (Credentials, error) {
			return PasswordCredentials("u", "p"), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	// Default policy must allow reads and block mutations.
	tags, err := client.Tags().List(context.Background())
	if err != nil || len(tags) != 1 || tags[0] != "lab" {
		t.Fatalf("Tags.List = %v, %v", tags, err)
	}
	if err := client.Tags().Create(context.Background(), "prod"); !errors.Is(err, ErrPolicyDenied) {
		t.Fatalf("Tags.Create under default policy = %v, want ErrPolicyDenied", err)
	}

	// HostTagsApi.GetHostTags MUST NOT be called when GetHostInfo says missing.
	ref, err := encodeDeviceRef(client.key, client.generation, "missing-host", "inst-1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Tags().GetDeviceTags(context.Background(), ref); err == nil {
		t.Fatal("expected error for missing host")
	}
	if hostTagsCalled.Load() {
		t.Fatal("HostTagsApi.GetHostTags was called without confirmed host existence!")
	}
}
