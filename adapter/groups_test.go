package kscapiadapter_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func TestGroupsRootsSessionReuseDeterminismAndPolicy(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "sess-1")
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeResponse(t, w, `{"PxgRetVal":0}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			name := "Managed devices"
			body := string(call.Body)
			if strings.Contains(body, `"nGroupId":1`) {
				name = "Unassigned devices"
			}
			kscapitest.WriteGroupInfo(t, w, call, name)
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		default:
			http.NotFound(w, r)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	var credentialCalls atomic.Int32
	newClient := func(auth adapter.Authorizer) *adapter.Client {
		t.Helper()
		c, err := adapter.NewClient(adapter.Config{
			Endpoint:         peer.Endpoint(),
			TargetGeneration: "gen-1",
			ReferenceKey:     key,
			RootCAs:          peer.CertPool(),
			Credentials: func(context.Context) (adapter.Credentials, error) {
				credentialCalls.Add(1)
				return adapter.PasswordCredentials("reader", "pw"), nil
			},
			Authorize: auth,
			Limits:    adapter.Limits{Timeout: 5 * time.Second, CleanupTimeout: time.Second},
		})
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		return c
	}
	c := newClient(nil)
	defer func() {
		if err := c.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	ctx, trace := telemetry.Start(t.Context(), nil)
	first, err := c.Groups().Roots(ctx)
	if err != nil || len(first.Items) != 2 || first.Coverage != adapter.CoverageComplete || first.HasMore == nil || *first.HasMore {
		t.Fatalf("first Roots: %+v err=%v", first, err)
	}
	if trace.Queue != 0 {
		t.Errorf("uncontended client recorded %v of queue time", trace.Queue)
	}
	second, err := c.Groups().Roots(context.Background())
	if err != nil || first.Items[0].Ref.String() != second.Items[0].Ref.String() {
		t.Fatalf("second Roots mismatch: %+v vs %+v err=%v", first, second, err)
	}
	if first.Items[0].Role != adapter.RoleManaged || first.Items[0].DisplayName != "Managed devices" ||
		first.Items[1].Role != adapter.RoleUnassigned || first.Items[1].DisplayName != "Unassigned devices" ||
		first.Items[0].Origin != adapter.OriginStandalone || first.Items[1].Origin != adapter.OriginStandalone {
		t.Fatalf("unexpected roots: %+v", first.Items)
	}
	if got := count(peer.Calls(), "/Session.StartSession"); got != 1 {
		t.Errorf("StartSession count = %d, want 1", got)
	}
	if got := count(peer.Calls(), "/HostGroup.GetGroupInfoEx"); got != 4 {
		t.Errorf("GetGroupInfo count = %d, want 4", got)
	}
	if got := credentialCalls.Load(); got != 1 {
		t.Errorf("credential provider calls = %d, want 1 across two operations on one session", got)
	}
	callsBeforeDenied := len(peer.Calls())
	denied := newClient(func(context.Context, adapter.Intent) error { return errors.New("denied") })
	if _, err := denied.Groups().Roots(context.Background()); err == nil {
		t.Fatal("Roots with denied policy unexpectedly succeeded")
	}
	if err := denied.Close(context.Background()); err != nil {
		t.Errorf("close denied client: %v", err)
	}
	if got := len(peer.Calls()); got != callsBeforeDenied {
		t.Errorf("KSC calls after denied operation = %d, want unchanged at %d", got, callsBeforeDenied)
	}
	callsBeforeResolvedDenial := peer.Calls()
	resolvedDenied := newClient(func(_ context.Context, intent adapter.Intent) error {
		if intent.ResolvedGroupID != nil {
			return errors.New("resolved group denied")
		}
		return nil
	})
	if _, err := resolvedDenied.Groups().Roots(context.Background()); err == nil {
		t.Fatal("Roots with denied resolved group unexpectedly succeeded")
	} else {
		var apiErr *adapter.Error
		if !errors.As(err, &apiErr) || apiErr.Code != "not_found" {
			t.Fatalf("resolved denial error = %v, want not_found", err)
		}
	}
	if err := resolvedDenied.Close(context.Background()); err != nil {
		t.Errorf("close resolved-denied client: %v", err)
	}
	resolvedCalls := peer.Calls()[len(callsBeforeResolvedDenial):]
	if got := count(resolvedCalls, "/HostGroup.GetGroupInfoEx"); got != 0 {
		t.Errorf("GetGroupInfo calls after resolved denial = %d, want 0", got)
	}
}
