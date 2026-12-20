package kscapiadapter_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestDevicesSearchAuthorizationPrecedesMAC(t *testing.T) {
	var deniedGroups []string
	c, peer, group := newSearchFixture(t, searchFixture{}, func(_ context.Context, intent adapter.Intent) error {
		if intent.Operation == adapter.OpSearchDevices {
			if intent.RequestedGroup == nil {
				return errors.New("requested group missing")
			}
			deniedGroups = append(deniedGroups, intent.RequestedGroup.String())
			return errors.New("policy denied")
		}
		return nil
	}, adapter.Limits{})
	defer closeAdapterClient(t, c)
	callsBefore := len(peer.Calls())
	forged := forgeGroupRef(t, group.String())
	validErr := searchError(t, c, group)
	forgedErr := searchError(t, c, forged)
	var validAPIError, forgedAPIError *adapter.Error
	if !errors.As(validErr, &validAPIError) || !errors.As(forgedErr, &forgedAPIError) ||
		validAPIError.Code != "forbidden" || forgedAPIError.Code != "forbidden" || validErr.Error() != forgedErr.Error() {
		t.Fatalf("valid ref error=%v, forged ref error=%v; want identical forbidden responses", validErr, forgedErr)
	}
	if len(deniedGroups) != 2 || deniedGroups[0] != group.String() || deniedGroups[1] != forged.String() {
		t.Fatalf("authorizer saw refs %v", deniedGroups)
	}
	if got := len(peer.Calls()); got != callsBefore {
		t.Fatalf("KSC calls after denied searches = %d, want unchanged at %d", got, callsBefore)
	}
}

func TestDevicesSearchAuthorizerCannotMutateResolvedTarget(t *testing.T) {
	authorize := func(_ context.Context, intent adapter.Intent) error {
		if intent.Operation == adapter.OpSearchDevices && intent.RequestedGroup != nil {
			if intent.RequestedGroup.IsZero() {
				t.Error("operation policy mutated the input to the resolved policy check")
			}
			*intent.RequestedGroup = adapter.GroupRef{}
		}
		if intent.ResolvedGroupID != nil {
			*intent.ResolvedGroupID = 999
		}
		if len(intent.Fields) > 0 {
			intent.Fields[0] = adapter.Status
		}
		return nil
	}
	c, peer, group := newSearchFixture(t, searchFixture{count: 0}, authorize, adapter.Limits{})
	defer closeAdapterClient(t, c)
	page, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{
		Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1,
	})
	if err != nil || page.Coverage != adapter.CoverageComplete {
		t.Fatalf("Search page=%+v err=%v", page, err)
	}
	for _, call := range peer.Calls() {
		if call.Method != "/api/v1.0/HostGroup.FindHosts" {
			continue
		}
		var payload struct {
			Filter string   `json:"wstrFilter"`
			Fields []string `json:"vecFieldsToReturn"`
		}
		if err := json.Unmarshal(call.Body, &payload); err != nil {
			t.Fatalf("decode search after authorizer mutation: %v", err)
		}
		if payload.Filter != "(KLHST_WKS_GROUPID = 55)" || !containsString(payload.Fields, "KLHST_WKS_DN") || containsString(payload.Fields, "KLHST_WKS_STATUS_ID") {
			t.Fatalf("authorizer changed native request: %+v", payload)
		}
		return
	}
	t.Fatal("FindHosts was not called")
}

func TestDevicesSearchCoverageAndIdentity(t *testing.T) {
	two := []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0), searchRow("host-b", "agent-b", 55, 0)}
	one := []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0)}
	noInstance := searchFixtureRow{hostName: "host-unresolved", displayName: stringPointer("Readable"), groupID: 55}
	nullDisplay := searchFixtureRow{hostName: "host-null", instanceID: "agent-null", displayNull: true, groupID: 55}
	cases := []struct {
		name       string
		fixture    searchFixture
		queryLimit int
		coverage   adapter.Coverage
		hasMore    *bool
		items      int
		wantRef    bool
		wantUnres  bool
		wantIssue  *adapter.IssueReason
	}{
		{name: "lookahead truncates", fixture: searchFixture{count: 2, rows: two}, queryLimit: 1, coverage: adapter.CoverageTruncated, hasMore: boolPointer(true), items: 1, wantRef: true},
		{name: "verified single visible result exhausts despite hidden matches", fixture: searchFixture{count: 1, rows: one}, queryLimit: 1, coverage: adapter.CoverageComplete, hasMore: boolPointer(false), items: 1, wantRef: true},
		{name: "empty direct group ignores populated descendants", fixture: searchFixture{count: 0}, queryLimit: 1, coverage: adapter.CoverageComplete, hasMore: boolPointer(false), items: 0},
		{name: "cap without lookahead evidence is unknown", fixture: searchFixture{count: 2, rows: one}, queryLimit: 1, coverage: adapter.CoverageUnknown, items: 1, wantRef: true},
		{name: "missing immutable ID remains unresolved", fixture: searchFixture{count: 1, rows: []searchFixtureRow{noInstance}}, queryLimit: 1, coverage: adapter.CoverageComplete, hasMore: boolPointer(false), items: 1, wantUnres: true},
		{name: "explicit null projection is distinguished", fixture: searchFixture{count: 1, rows: []searchFixtureRow{nullDisplay}}, queryLimit: 1, coverage: adapter.CoverageComplete, hasMore: boolPointer(false), items: 1, wantRef: true, wantIssue: issuePointer(adapter.IssueNull)},
		{name: "overlong identity remains unresolved", fixture: searchFixture{count: 1, rows: []searchFixtureRow{searchRow(strings.Repeat("h", 800), "agent-long", 55, 0)}}, queryLimit: 1, coverage: adapter.CoverageComplete, hasMore: boolPointer(false), items: 1, wantUnres: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, peer, group := newSearchFixture(t, tc.fixture, allowAllIntents, adapter.Limits{})
			defer closeAdapterClient(t, c)
			page, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{
				Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: tc.queryLimit,
			})
			if err != nil {
				t.Fatalf("Search: %v", err)
			}
			if len(page.Items) != tc.items || page.Coverage != tc.coverage || !equalBoolPointer(page.HasMore, tc.hasMore) {
				t.Fatalf("page = %+v, want items=%d coverage=%s has_more=%v", page, tc.items, tc.coverage, tc.hasMore)
			}
			if tc.items > 0 {
				got := page.Items[0]
				if (got.Ref != nil) != tc.wantRef || (got.Unresolved != "") != tc.wantUnres {
					t.Fatalf("identity = ref:%v unresolved:%q", got.Ref, got.Unresolved)
				}
				if got.DisplayName == nil && tc.wantIssue == nil {
					t.Fatal("requested display_name is absent without an issue")
				}
				if tc.wantIssue != nil && (len(got.Issues) != 1 || got.Issues[0].Reason != *tc.wantIssue) {
					t.Fatalf("field issues=%+v, want reason %q", got.Issues, *tc.wantIssue)
				}
			}
			if tc.name == "lookahead truncates" && (len(page.Items) != 1 || page.Items[0].Ref == nil) {
				t.Fatalf("lookahead row leaked or delivered row unresolved: %+v", page.Items)
			}
			if tc.name == "empty direct group ignores populated descendants" {
				if got := count(peer.Calls(), "/HostGroup.FindHosts"); got != 1 {
					t.Fatalf("direct FindHosts calls = %d, want 1", got)
				}
				for _, call := range peer.Calls() {
					if strings.Contains(call.Method, "FindGroups") || strings.Contains(call.Method, "GetSubgroups") {
						t.Fatalf("descendant traversal call: %s", call.Method)
					}
				}
			}
		})
	}
}

func TestDevicesSearchPartialFailureReleasesAndRejectsOwnershipContradiction(t *testing.T) {
	t.Run("partial chunk failure", func(t *testing.T) {
		fixture := searchFixture{count: 3, rows: []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0)}, failAtStart: 1}
		c, peer, group := newSearchFixture(t, fixture, allowAllIntents, adapter.Limits{})
		defer closeAdapterClient(t, c)
		page, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 2})
		var structured *adapter.Error
		if err == nil || !errors.As(err, &structured) || structured != page.Error || len(page.Items) != 1 || page.Coverage != adapter.CoveragePartial || page.HasMore != nil || pageError(page) == nil {
			t.Fatalf("partial page=%+v err=%v", page, err)
		}
		if structured.Outcome != "partial" || structured.RequestID == "" || structured.Recovery == "" {
			t.Error("missing direct error outcome, recovery or correlation")
		}
		if got := count(peer.Calls(), "/ChunkAccessor.Release"); got != 1 {
			t.Fatalf("release calls=%d, want 1 after chunk failure", got)
		}
		if got := count(peer.Calls(), "/HostGroup.FindHosts"); got != 1 {
			t.Fatalf("FindHosts calls=%d, want 1", got)
		}
	})

	t.Run("lookahead ownership contradiction rejects whole page", func(t *testing.T) {
		rows := []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0), searchRow("foreign", "agent-b", 99, 0)}
		c, peer, group := newSearchFixture(t, searchFixture{count: 2, rows: rows}, allowAllIntents, adapter.Limits{})
		defer closeAdapterClient(t, c)
		page, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1})
		if err == nil || len(page.Items) != 0 || page.Coverage != adapter.CoverageUnknown || page.HasMore != nil {
			t.Fatalf("contradictory page=%+v err=%v, want rejected with CoverageUnknown and no disclosure", page, err)
		}
		if got := count(peer.Calls(), "/ChunkAccessor.Release"); got != 1 {
			t.Fatalf("release calls=%d, want 1", got)
		}
	})
}

func TestDevicesSearchBudgetAndCanceledCleanup(t *testing.T) {
	t.Run("ordinary budget denies acquisition locally", func(t *testing.T) {
		c, peer, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0)}}, allowAllIntents, adapter.Limits{MaxRPCs: 3})
		defer closeAdapterClient(t, c)
		before := len(peer.Calls())
		_, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1})
		if err == nil {
			t.Fatal("Search unexpectedly acquired an accessor after ordinary budget was exhausted")
		}
		if got := len(peer.Calls()); got-before != 2 || count(peer.Calls()[before:], "/HostGroup.FindHosts") != 0 {
			t.Fatalf("post-resolution calls=%v; expected no FindHosts dispatch", peer.Calls()[before:])
		}
	})

	t.Run("configured row cap bounds default and explicit limits", func(t *testing.T) {
		c, peer, group := newSearchFixture(t, searchFixture{count: 0}, allowAllIntents, adapter.Limits{MaxRows: 10})
		defer closeAdapterClient(t, c)
		page, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}})
		if err != nil || page.Coverage != adapter.CoverageComplete {
			t.Fatalf("default search page=%+v err=%v", page, err)
		}
		var foundLimit int
		for _, call := range peer.Calls() {
			if call.Method != "/api/v1.0/HostGroup.FindHosts" {
				continue
			}
			var request struct {
				Params struct {
					RowsLimit int `json:"KLGRP_HST_ROWS_COUNT_LIMIT"`
				} `json:"pParams"`
			}
			if err := json.Unmarshal(call.Body, &request); err != nil {
				t.Fatalf("decode default FindHosts request: %v", err)
			}
			foundLimit = request.Params.RowsLimit
		}
		if foundLimit != 11 {
			t.Fatalf("default server row limit=%d, want configured max rows + lookahead = 11", foundLimit)
		}
		before := len(peer.Calls())
		_, err = c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 11})
		if err == nil || len(peer.Calls()) != before {
			t.Fatalf("explicit limit above configured cap err=%v, KSC calls before=%d after=%d", err, before, len(peer.Calls()))
		}
	})

	t.Run("canceled operation still releases through reserve and records warning", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		fixture := searchFixture{
			count: 2, rows: []searchFixtureRow{searchRow("host-a", "agent-a", 55, 0)},
			cancelAtStart: 1, cancelSearch: cancel, releaseFails: true,
		}
		c, peer, group := newSearchFixture(t, fixture, allowAllIntents, adapter.Limits{})
		defer closeAdapterClient(t, c)
		page, err := c.Devices().Search(ctx, adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1})
		cancel()
		if err == nil || !errors.Is(err, context.Canceled) || len(page.Items) != 1 || page.Coverage != adapter.CoveragePartial || len(page.Warnings) != 1 {
			t.Fatalf("canceled page=%+v err=%v, want partial result and cleanup warning", page, err)
		}
		if got := count(peer.Calls(), "/ChunkAccessor.Release"); got != 1 {
			t.Fatalf("release calls before Close=%d, want 1", got)
		}
	})
}

func TestSearchPreservesCleanupOwnershipOnBadFindHostsResponses(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		fixture                               searchFixture
		wantRelease, wantRetire, wantWarnings int
	}{
		{name: "lost reply", fixture: searchFixture{dropFindReply: true}, wantRetire: 1, wantWarnings: 1},
		{name: "missing handle", fixture: searchFixture{findReply: `{"PxgRetVal":2}`}, wantRetire: 1, wantWarnings: 1},
		{name: "known handle missing count", fixture: searchFixture{findReply: `{"strAccessor":"known"}`}, wantRelease: 1},
		{name: "malformed count", fixture: searchFixture{findReply: `{"PxgRetVal":"1","strAccessor":"known"}`}, wantRelease: 1},
		{name: "confirmed rejection", fixture: searchFixture{findReply: `{"PxgError":{"module":"KLSTD","code":1184}}`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer, group := newSearchFixture(t, tc.fixture, allowAllIntents, adapter.Limits{})
			defer closeAdapterClient(t, c)
			page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}})
			if err == nil || len(page.Items) != 0 || len(page.Warnings) != tc.wantWarnings {
				t.Errorf("page = %+v, error = %v", page, err)
			}
			calls := peer.Calls()
			if count(calls, "/HostGroup.FindHosts") != 1 || count(calls, "/ChunkAccessor.Release") != tc.wantRelease || count(calls, "/Session.EndSession") != tc.wantRetire {
				t.Fatalf("find, release, end counts = %d, %d, %d", count(calls, "/HostGroup.FindHosts"), count(calls, "/ChunkAccessor.Release"), count(calls, "/Session.EndSession"))
			}
			if _, err := c.Groups().Roots(t.Context()); err != nil {
				t.Fatalf("next operation: %v", err)
			}
			if got := count(peer.Calls(), "/Session.StartSession"); got != 1+tc.wantRetire {
				t.Errorf("starts = %d", got)
			}
		})
	}
}

func TestSearchProjectionDefaultsOnlyWhenOmitted(t *testing.T) {
	c, peer, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host", "agent", 55, 0)}}, allowAllIntents, adapter.Limits{})
	defer closeAdapterClient(t, c)
	for _, fields := range [][]adapter.DeviceField{{}, {"field-canary"}} {
		_, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: fields})
		if err == nil || strings.Contains(err.Error(), "field-canary") || len(peer.Calls()) != 0 {
			t.Error("expected a safe local projection failure")
		}
	}
	page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group})
	if err != nil || len(page.Items) != 1 || page.Items[0].DisplayName == nil {
		t.Errorf("default projection = %+v, %v", page, err)
	}
}

func TestDiscoverSelectableFieldAndSearch(t *testing.T) {
	client, peer, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host", "agent", 55, 0)}}, allowAllIntents, adapter.Limits{})
	defer closeAdapterClient(t, client)
	fields, err := client.Devices().DescribeFields(t.Context(), adapter.FieldQuery{Use: "select"})
	if err != nil || len(fields.Items) != 4 || len(peer.Calls()) != 0 {
		t.Fatalf("discovery=%+v err=%v", fields, err)
	}
	page, err := client.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{fields.Items[0].ID}})
	if err != nil || len(page.Items) != 1 || page.Items[0].DisplayName == nil {
		t.Fatalf("search=%+v err=%v", page, err)
	}
}

func TestDeviceFQDNProjection(t *testing.T) {
	row := searchRow("host", "agent", 55, 0)
	row.fqdn = new("single-label")
	c, _, group := newSearchFixture(t, searchFixture{count: 2, rows: []searchFixtureRow{row, searchRow("other", "agent2", 55, 0)}}, allowAllIntents, adapter.Limits{})
	defer closeAdapterClient(t, c)
	page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.FQDN}})
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	a, b := page.Items[0], page.Items[1]
	if a.FQDN == nil || *a.FQDN != "single-label" || a.DisplayName != nil || len(a.Issues) != 0 || b.DisplayName != nil || len(b.Issues) != 1 || b.Issues[0].Field != adapter.FQDN || b.Issues[0].Reason != adapter.IssueUnknown {
		t.Fatalf("unexpected projection %+v", page)
	}
}

func TestDeviceLiteralSearch(t *testing.T) {
	fixture := searchFixture{wantFilter: `(&(KLHST_WKS_GROUPID = 55)(KLHST_WKS_DN = "a""b"))`}
	checks := 0
	c, peer, group := newSearchFixture(t, fixture, func(_ context.Context, i adapter.Intent) error {
		if i.Operation == adapter.OpSearchDevices {
			if i.Filter == nil || i.Filter.Value != `a"b` {
				t.Fatal("missing filter in authorization")
			}
			i.Filter.Value = "changed"
			checks++
		}
		return nil
	}, adapter.Limits{})
	defer closeAdapterClient(t, c)
	for _, v := range []string{"", "*", "?", "[", "]", "\x00", "\n", strings.Repeat("a", 257), "\xff"} {
		_, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Filter: &adapter.DeviceFilter{Field: adapter.DisplayName, Op: "eq", Value: v}})
		if err == nil || len(peer.Calls()) != 0 {
			t.Fatal("invalid literal reached KSC")
		}
	}
	_, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.FQDN}, Filter: &adapter.DeviceFilter{Field: adapter.DisplayName, Op: "eq", Value: `a"b`}})
	if err != nil || checks != 2 || count(peer.Calls(), "FindHosts") != 1 {
		t.Fatalf("checks=%d err=%v", checks, err)
	}
}

func TestProjectionRemainsStableDuringAuthorization(t *testing.T) {
	fields := []adapter.DeviceField{adapter.DisplayName}
	c, _, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host", "agent", 55, 0)}}, func(_ context.Context, i adapter.Intent) error {
		if i.Operation == adapter.OpSearchDevices {
			fields[0] = adapter.FQDN
		}
		return nil
	}, adapter.Limits{})
	defer closeAdapterClient(t, c)
	page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: fields})
	if err != nil || len(page.Items) != 1 || page.Items[0].DisplayName == nil {
		t.Fatalf("projection changed: %+v %v", page, err)
	}
}

func TestLastSeenProjection(t *testing.T) {
	for _, tc := range []struct {
		name, wire string
		issue      adapter.IssueReason
		invalid    bool
	}{
		{name: "utc", wire: `{"type":"datetime","value":"2026-12-18T07:45:23Z"}`},
		{name: "missing", issue: adapter.IssueUnknown},
		{name: "null", wire: "null", issue: adapter.IssueNull},
		{name: "wrong type", wire: `{"type":"string","value":"2026-12-18T07:45:23Z"}`, invalid: true},
		{name: "bad timestamp", wire: `{"type":"datetime","value":"bad"}`, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := searchRow("host", "agent", 55, 0)
			if tc.wire != "" {
				row.lastSeen = json.RawMessage(tc.wire)
			}
			c, peer, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{row}}, allowAllIntents, adapter.Limits{})
			defer closeAdapterClient(t, c)
			page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.LastSeen}})
			if count(peer.Calls(), "ChunkAccessor.Release") != 1 {
				t.Fatalf("missing release: %v", err)
			}
			if tc.invalid {
				if err == nil || len(page.Items) != 0 {
					t.Fatal("accepted invalid timestamp")
				}
				return
			}
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("search: %v", err)
			}
			d := page.Items[0]
			if tc.issue != "" {
				if d.LastSeen != nil || len(d.Issues) != 1 || d.Issues[0].Field != adapter.LastSeen || d.Issues[0].Reason != tc.issue {
					t.Fatal("wrong presence")
				}
				return
			}
			if d.DisplayName != nil || d.LastSeen == nil || d.LastSeen.Format("2006-01-02T15:04:05Z07:00") != "2026-12-18T07:45:23Z" {
				t.Fatal("wrong projection")
			}
		})
	}
}

func TestDeviceStatus(t *testing.T) {
	for _, tc := range []struct {
		code  string
		state adapter.StatusState
	}{
		{"0", adapter.StatusOK}, {"1", adapter.StatusCritical}, {"2", adapter.StatusWarning}, {"99", adapter.StatusUnknown}, {"null", ""}, {"", ""},
	} {
		t.Run(tc.code, func(t *testing.T) {
			row := searchRow("host", "agent", 55, 0)
			if tc.code != "" {
				row.status = json.RawMessage(tc.code)
			}
			c, _, group := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{row}}, allowAllIntents, adapter.Limits{})
			defer closeAdapterClient(t, c)
			page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.Status}})
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("status: %v", err)
			}
			d := page.Items[0]
			if tc.state == "" {
				reason := adapter.IssueUnknown
				if tc.code == "null" {
					reason = adapter.IssueNull
				}
				if d.Status != nil || len(d.Issues) != 1 || d.Issues[0].Reason != reason {
					t.Fatal("incorrect missing status")
				}
				return
			}
			if d.Status == nil || d.Status.State != tc.state || len(d.Issues) != 0 {
				t.Fatal("wrong state")
			}
			if tc.state == adapter.StatusUnknown && (d.Status.RawCode == nil || *d.Status.RawCode != 99) {
				t.Fatal("lost unknown code")
			}
		})
	}
}

func TestDeviceGetChecksIdentityAndScope(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		deny, ok    bool
	}{
		{name: "visible", reply: `{"KLHST_WKS_HOSTNAME":"host","KLHST_INSTANCEID":"agent","KLVSRV_ID":0,"KLHST_WKS_GROUPID":7,"KLHST_WKS_DN":"current"}`, ok: true},
		{name: "deleted"},
		{name: "missing agent", reply: `{"KLHST_WKS_HOSTNAME":"host","KLVSRV_ID":0,"KLHST_WKS_GROUPID":7}`},
		{name: "missing group", reply: `{"KLHST_WKS_HOSTNAME":"host","KLHST_INSTANCEID":"agent","KLVSRV_ID":0}`},
		{name: "wrong host", reply: `{"KLHST_WKS_HOSTNAME":"other","KLHST_INSTANCEID":"agent","KLVSRV_ID":0,"KLHST_WKS_GROUPID":7}`},
		{name: "replaced", reply: `{"KLHST_WKS_HOSTNAME":"host","KLHST_INSTANCEID":"other","KLVSRV_ID":0,"KLHST_WKS_GROUPID":7}`},
		{name: "different owner", reply: `{"KLHST_WKS_HOSTNAME":"host","KLHST_INSTANCEID":"agent","KLVSRV_ID":2,"KLHST_WKS_GROUPID":7}`},
		{name: "moved outside grant", reply: `{"KLHST_WKS_HOSTNAME":"host","KLHST_INSTANCEID":"agent","KLVSRV_ID":0,"KLHST_WKS_GROUPID":7}`, deny: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer, g := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host", "agent", 55, 0)}, detail: tc.reply, wantDescending: true, wantFilter: `(&(KLHST_WKS_GROUPID = 55)(KLHST_WKS_DN = "host"))`}, func(_ context.Context, i adapter.Intent) error {
				if i.Operation == adapter.OpGetDevice && i.ResolvedGroupID != nil && *i.ResolvedGroupID == 7 && tc.deny {
					return errors.New("denied")
				}
				return nil
			}, adapter.Limits{})
			defer closeAdapterClient(t, c)
			page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: g, Sort: []adapter.DeviceSort{{Field: adapter.DisplayName, Order: "desc"}}, Filter: adapter.DisplayNameIs("host")})
			if err != nil || len(page.Items) != 1 {
				t.Fatalf("search: %v", err)
			}
			d, err := c.Devices().Get(t.Context(), *page.Items[0].Ref, []adapter.DeviceField{adapter.DisplayName})
			if count(peer.Calls(), "FindHosts") != 1 || count(peer.Calls(), "GetHostInfo") != 1 {
				t.Fatal("expected one direct lookup")
			}
			if tc.ok {
				if err != nil || d.DisplayName == nil || *d.DisplayName != "current" || d.Ref == nil || *d.Ref != *page.Items[0].Ref {
					t.Fatalf("detail: %v", err)
				}
				return
			}
			var e *adapter.Error
			if !errors.As(err, &e) || e.Code != adapter.ErrNotFound || d.Ref != nil {
				t.Fatalf("expected concealed lookup, got %v", err)
			}
		})
	}
}

func TestDeviceGetPolicyBeforeTag(t *testing.T) {
	deny := true
	c, peer, g := newSearchFixture(t, searchFixture{count: 1, rows: []searchFixtureRow{searchRow("host", "agent", 55, 0)}}, func(_ context.Context, i adapter.Intent) error {
		if i.Operation == adapter.OpGetDevice && deny {
			return errors.New("denied")
		}
		return nil
	}, adapter.Limits{})
	defer closeAdapterClient(t, c)
	page, err := c.Devices().Search(t.Context(), adapter.DeviceQuery{Group: g})
	if err != nil || len(page.Items) != 1 || page.Items[0].Ref == nil {
		t.Fatalf("search: %v", err)
	}
	ref := *page.Items[0].Ref
	bad, err := adapter.ParseDeviceRef(flipTag(t, ref.String(), "dev_1_"))
	if err != nil {
		t.Fatal(err)
	}
	before := len(peer.Calls())
	for _, tc := range []struct {
		name string
		ref  adapter.DeviceRef
		deny bool
		want adapter.ErrorCode
	}{
		{"denied", ref, true, adapter.ErrForbidden}, {"denied forged", bad, true, adapter.ErrForbidden}, {"allowed forged", bad, false, adapter.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deny = tc.deny
			_, err := c.Devices().Get(t.Context(), tc.ref, nil)
			var e *adapter.Error
			if !errors.As(err, &e) || e.Code != tc.want || len(peer.Calls()) != before {
				t.Fatalf("unexpected lookup or error: %v", err)
			}
		})
	}
}
