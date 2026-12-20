package kscapiadapter_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func TestNewClientValidationRejectsInvalidConfig(t *testing.T) {
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{1}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	var credentialCalls atomic.Int32
	base := adapter.Config{
		Endpoint:         "https://example.invalid:13299",
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		Credentials: func(context.Context) (adapter.Credentials, error) {
			credentialCalls.Add(1)
			return adapter.PasswordCredentials("reader", "secret"), nil
		},
	}
	cases := []struct {
		name   string
		mutate func(*adapter.Config)
	}{
		{"http scheme", func(c *adapter.Config) { c.Endpoint = "http://example.invalid:13299" }},
		{"invalid generation", func(c *adapter.Config) { c.TargetGeneration = "invalid\xff" }},
		{"missing port", func(c *adapter.Config) { c.Endpoint = "https://example.invalid" }},
		{"non-root path", func(c *adapter.Config) { c.Endpoint = "https://example.invalid:13299/api" }},
		{"query", func(c *adapter.Config) { c.Endpoint = "https://example.invalid:13299?" }},
		{"fragment", func(c *adapter.Config) { c.Endpoint = "https://example.invalid:13299#" }},
		{"userinfo", func(c *adapter.Config) { c.Endpoint = "https://user:pass@example.invalid:13299" }},
		{"invalid port", func(c *adapter.Config) { c.Endpoint = "https://example.invalid:99999" }},
		{"virtual server", func(c *adapter.Config) { c.VirtualServer = "tenant-a" }},
		{"service mode nil auth", func(c *adapter.Config) { c.ServiceMode = true }},
		{"negative timeout", func(c *adapter.Config) { c.Limits.Timeout = -time.Second }},
		{"empty generation", func(c *adapter.Config) { c.TargetGeneration = "" }},
		{"zero key", func(c *adapter.Config) { c.ReferenceKey = adapter.ReferenceKey{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.mutate(&cfg)
			if _, err := adapter.NewClient(cfg); err == nil {
				t.Fatal("NewClient unexpectedly accepted invalid config")
			}
		})
	}
	if got := credentialCalls.Load(); got != 0 {
		t.Fatalf("credential provider calls = %d, want 0 during config validation", got)
	}
}

func TestZeroValueClientCloseReturnsError(t *testing.T) {
	var client adapter.Client
	if err := client.Close(context.Background()); err == nil {
		t.Fatal("Close on an uninitialized client unexpectedly succeeded")
	}
	var apiErr *adapter.Error
	if _, err := client.Groups().Roots(context.Background()); !errors.As(err, &apiErr) || apiErr.Code != adapter.ErrInvalidConfiguration {
		t.Fatalf("zero-value Roots err = %v, want %s", err, adapter.ErrInvalidConfiguration)
	}
	group, err := adapter.ParseGroupRef("grp_1_" + base64.RawURLEncoding.EncodeToString(append([]byte(`["unassigned"]`), bytes.Repeat([]byte{1}, 32)...)))
	if err != nil {
		t.Fatalf("ParseGroupRef: %v", err)
	}
	if _, err := client.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}}); !errors.As(err, &apiErr) || apiErr.Code != adapter.ErrInvalidConfiguration {
		t.Fatalf("zero-value Search err = %v, want %s", err, adapter.ErrInvalidConfiguration)
	}
}

func TestCanceledContextReturnsCanceledCodeNotTimeout(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{0x21}, 32))
	if err != nil {
		t.Fatal(err)
	}
	c, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "cancel-gen",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer closeAdapterClient(t, c)
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.Groups().Roots(canceledCtx)
	var apiErr *adapter.Error
	if !errors.As(err, &apiErr) || apiErr.Code != adapter.ErrCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Roots err = %v (code %q), want %s wrapping context.Canceled", err, errorCode(apiErr), adapter.ErrCanceled)
	}
}

func errorCode(err *adapter.Error) adapter.ErrorCode {
	if err == nil {
		return ""
	}
	return err.Code
}

func TestClientCancellationAndCloseWakeQueuedOperations(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	entered := make(chan struct{})
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "sess-1")
		case "/api/v1.0/HostGroup.GroupIdGroups":
			close(entered)
			<-r.Context().Done()
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		default:
			http.NotFound(w, r)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	c, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "gen-1",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
		Limits: adapter.Limits{Timeout: 5 * time.Second, CleanupTimeout: time.Second},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	firstDone := make(chan error, 1)
	go func() {
		_, err := c.Groups().Roots(context.Background())
		firstDone <- err
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first Roots did not reach KSC")
	}
	// The first operation holds the session through the caller's deadline.
	waitCtx, stopWaiting := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer stopWaiting()
	waitCtx, trace := telemetry.Start(waitCtx, nil)
	if _, err := c.Groups().Roots(waitCtx); !errors.Is(err, context.DeadlineExceeded) || trace.Queue <= 0 || trace.RPCs != 0 {
		t.Errorf("queued deadline: err=%v queue=%v RPCs=%d", err, trace.Queue, trace.RPCs)
	}
	queuedCtx, cancelQueued := context.WithCancel(context.Background())
	queuedDone := make(chan error, 1)
	go func() {
		_, err := c.Groups().Roots(queuedCtx)
		queuedDone <- err
	}()
	cancelQueued()
	if err := <-queuedDone; !errors.Is(err, context.Canceled) {
		t.Errorf("queued Roots error = %v, want context cancellation", err)
	}
	if err := c.Close(context.Background()); err != nil {
		t.Errorf("Close: %v", err)
	}
	if err := <-firstDone; err == nil {
		t.Error("active Roots unexpectedly succeeded after Close canceled it")
	}
	if got := count(peer.Calls(), "/HostGroup.GroupIdGroups"); got != 1 {
		t.Errorf("GroupIdGroups calls = %d, want 1; queued operation must not dispatch", got)
	}
}

func TestClientPassesTOTPProviderToKSCAuthentication(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			if strings.HasPrefix(call.Auth, "KSCBasic ") {
				w.Header().Set("WWW-Authenticate", `KSCMFA type="totp", lengthHint="6"`)
				w.Header().Set("X-KSC-Session", "provisional")
				w.WriteHeader(http.StatusUnauthorized)
				writeResponse(t, w, `{"PxgError":{"module":"TEST","code":1,"subcode":0,"message":"MFA required"}}`)
				return
			}
			if call.Auth != `KSCMFA totp="007321"` || call.Session != "provisional" {
				t.Errorf("MFA request auth=%q session=%q", call.Auth, call.Session)
			}
			kscapitest.WriteSession(t, w, "authenticated")
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeResponse(t, w, `{"PxgRetVal":0}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			kscapitest.WriteGroupInfo(t, w, call, "root")
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		default:
			http.NotFound(w, r)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{0x13}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	var totpCalls atomic.Int32
	c, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "mfa-generation",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
		TOTP: func(context.Context) (string, error) {
			totpCalls.Add(1)
			return "007321", nil
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer func() {
		if err := c.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()
	if _, err := c.Groups().Roots(context.Background()); err != nil {
		t.Fatalf("Roots after TOTP: %v", err)
	}
	if got := totpCalls.Load(); got != 1 {
		t.Errorf("TOTP callback calls = %d, want 1", got)
	}
}

type secretCause struct{ Secret string }

func (e secretCause) Error() string { return e.Secret }

func TestSecretsStayOutOfFormattingAndSerialization(t *testing.T) {
	const canary = "credential-canary"
	failure := &adapter.Error{Code: adapter.ErrUpstreamError, Err: secretCause{Secret: canary}}
	for name, value := range map[string]any{
		"credentials": adapter.PasswordCredentials(canary, canary),
		"error":       failure,
		"error value": *failure,
	} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var logs bytes.Buffer
			for _, handler := range []slog.Handler{slog.NewTextHandler(&logs, nil), slog.NewJSONHandler(&logs, nil)} {
				slog.New(handler).Info("diagnostic", "value", value)
			}
			for _, out := range []string{string(encoded), logs.String(), fmt.Sprintf("%v %+v %#v", value, value, value)} {
				if strings.Contains(out, canary) {
					t.Error("secret leaked in serialized or formatted value")
				}
			}
		})
	}
}

func TestConcurrentCloseHonorsWaiterAndReleasesBeforeEndSession(t *testing.T) {
	entered, proceed := make(chan struct{}), make(chan struct{})
	c, peer, group := newSearchFixture(t, searchFixture{beforeRelease: func() { close(entered); <-proceed }}, allowAllIntents, adapter.Limits{CleanupTimeout: 2 * time.Second})
	searchDone := make(chan error, 1)
	go func() {
		_, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group})
		searchDone <- err
	}()
	select {
	case <-entered:
	case err := <-searchDone:
		t.Fatalf("search ended before Release: %v", err)
	}
	first := make(chan error, 1)
	go func() { first <- c.Close(t.Context()) }()
	// An operation waiting behind the release is woken as soon as Close owns shutdown.
	if _, err := c.Groups().Roots(t.Context()); !errors.Is(err, adapter.ErrClosed) {
		t.Errorf("queued request got %v", err)
	}
	waitCtx, cancel := context.WithCancel(t.Context())
	cancel()
	waiter := make(chan error, 1)
	go func() { waiter <- c.Close(waitCtx) }()
	var waiterErr error
	select {
	case waiterErr = <-waiter:
		close(proceed)
	case <-time.After(300 * time.Millisecond):
		t.Error("canceled concurrent Close blocked behind active cleanup")
		close(proceed)
		waiterErr = <-waiter
	}
	if !errors.Is(waiterErr, context.Canceled) {
		t.Errorf("concurrent Close = %v", waiterErr)
	}
	if err := <-searchDone; err != nil {
		t.Errorf("confirmed result lost: %v", err)
	}
	if err := <-first; err != nil {
		t.Errorf("first Close = %v", err)
	}
	if err := c.Close(waitCtx); err != nil {
		t.Errorf("terminal Close = %v", err)
	}
	calls := peer.Calls()
	if len(calls) < 2 || !strings.HasSuffix(calls[len(calls)-2].Method, "/ChunkAccessor.Release") || !strings.HasSuffix(calls[len(calls)-1].Method, "/Session.EndSession") || count(calls, "/Session.EndSession") != 1 {
		t.Error("expected exactly one EndSession after Release")
	}
}

func TestShutdownDeadlinePreventsLateProvisionalCleanup(t *testing.T) {
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call kscapitest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			w.Header().Set("X-KSC-Session", "provisional")
			w.Header().Set("WWW-Authenticate", `KSCMFA type="totp"`)
			w.WriteHeader(http.StatusUnauthorized)
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	entered, proceed := make(chan struct{}), make(chan struct{})
	c, err := adapter.NewClient(adapter.Config{Endpoint: peer.Endpoint(), RootCAs: peer.CertPool(), TargetGeneration: "test", ReferenceKey: key,
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
		TOTP:   func(ctx context.Context) (string, error) { close(entered); <-proceed; return "", ctx.Err() },
		Limits: adapter.Limits{CleanupTimeout: 100 * time.Millisecond}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := c.Groups().Roots(t.Context()); done <- err }()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("Roots returned before TOTP: %v", err)
	}
	err = c.Close(t.Context())
	close(proceed)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Close should report incomplete cleanup: %v", err)
	}
	if err := <-done; err == nil {
		t.Error("canceled login succeeded")
	}
	if got := count(peer.Calls(), "/Session.EndSession"); got != 0 {
		t.Errorf("sent %d RPCs after shutdown deadline", got)
	}
}

func TestCancellationDuringAuthorizationPreservesOutcome(t *testing.T) {
	for _, tc := range []struct {
		name      string
		operation adapter.Operation
		resolved  bool
	}{
		{name: "root list", operation: adapter.OpListGroupRoots},
		{name: "resolved root", operation: adapter.OpListGroupRoots, resolved: true},
		{name: "search", operation: adapter.OpSearchDevices},
		{name: "resolved search", operation: adapter.OpSearchDevices, resolved: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			active := false
			authorize := func(opCtx context.Context, intent adapter.Intent) error {
				if active && (intent.ResolvedGroupID != nil) == tc.resolved {
					cancel()
					return opCtx.Err()
				}
				return nil
			}
			client, peer, group := newSearchFixture(t, searchFixture{}, authorize, adapter.Limits{})
			defer closeAdapterClient(t, client)
			active = true
			var err error
			if tc.operation == adapter.OpListGroupRoots {
				_, err = client.Groups().Roots(ctx)
			} else {
				_, err = client.Devices().Search(ctx, adapter.DeviceQuery{Group: group})
			}
			var failure *adapter.Error
			if !errors.As(err, &failure) || failure.Code != adapter.ErrCanceled || !errors.Is(err, context.Canceled) {
				t.Errorf("canceled policy check returned %v", err)
			}
			calls := peer.Calls()
			if !tc.resolved && len(calls) != 0 || count(calls, "/HostGroup.FindHosts")+count(calls, "/HostGroup.GetGroupInfoEx") != 0 {
				t.Error("canceled policy check allowed a protected read")
			}
		})
	}
}
