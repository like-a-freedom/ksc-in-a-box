package kscapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
	"testing"
)

func TestW6PolicyCompleteness(t *testing.T) {
	policies := w6AccessTopoMethodPolicies()
	if len(policies) != 92 {
		t.Fatalf("expected 92 W6 method policies, got %d", len(policies))
	}

	expectedClasses := map[string]int{
		"HstAccessControl":   26,
		"SecurityPolicy":     14,
		"SecurityPolicy3":    10,
		"TotpGlobalSettings": 5,
		"TotpUserSettings":   7,
		"CgwHelper":          3,
		"GatewayConnection":  5,
		"GroupSync":          3,
		"GroupSyncIterator":  2,
		"ServerHierarchy":    6,
		"VServers":           9,
		"VServers2":          2,
	}

	counts := make(map[string]int, len(expectedClasses))
	for method, policy := range policies {
		if !strings.HasPrefix(method, "/api/v1.0/") {
			t.Errorf("method %q missing /api/v1.0/ prefix", method)
		}
		rest := strings.TrimPrefix(method, "/api/v1.0/")
		cls, name, ok := strings.Cut(rest, ".")
		if !ok || cls == "" || name == "" {
			t.Errorf("malformed method path %q", method)
			continue
		}
		counts[cls]++

		if policy.ackOnly && policy.rawDecode {
			t.Errorf("method %q cannot set both ackOnly and rawDecode", method)
		}
	}

	for cls, want := range expectedClasses {
		if got := counts[cls]; got != want {
			t.Errorf("class %s: got %d methods, want %d", cls, got, want)
		}
	}
	for cls, got := range counts {
		if _, ok := expectedClasses[cls]; !ok {
			t.Errorf("unexpected class %s with %d methods", cls, got)
		}
	}

	// Verify vendor typo method is registered verbatim and spelled variant is not.
	if _, ok := policies[W6MethodTotpUserAddToTotpRequrementExcep]; !ok {
		t.Fatalf("missing live vendor method %s", W6MethodTotpUserAddToTotpRequrementExcep)
	}
	if _, ok := policies["/api/v1.0/TotpUserSettings.AddUserToTotpRequirementExceptions"]; ok {
		t.Fatalf("incorrectly registered non-existent spelling AddUserToTotpRequirementExceptions")
	}

	// Spot-check critical non-PxgRetVal / replay-unsafe flags verified live.
	checks := []struct {
		method string
		want   methodPolicy
	}{
		{W6MethodHstAccessGetScObjectAcl, methodPolicy{rawDecode: true}},
		{W6MethodHstAccessGetVisualView, methodPolicy{rawDecode: true}},
		{W6MethodHstAccessGetAccessibleFuncAreas, methodPolicy{rawDecode: true}},
		{W6MethodHstAccessFindRoles, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodHstAccessFindTrustees, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodSecPolicyGetCurrentUserId, methodPolicy{rawDecode: true}},
		{W6MethodSecPolicyGetCurrentUserId2, methodPolicy{rawDecode: true}},
		{W6MethodSecPolicyGetUsers, methodPolicy{}},
		{W6MethodTotpGlobalGetSettings, methodPolicy{rawDecode: true}},
		{W6MethodTotpGlobalIfCanConfigure2Fa, methodPolicy{rawDecode: true}},
		{W6MethodTotpUserIfCanClear2FaSecret, methodPolicy{rawDecode: true}},
		{W6MethodTotpUserCheck2FaForUser, methodPolicy{replayUnsafe: true}},
		{W6MethodSrvHierFindSlaveServers, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodGroupSyncIterGetNextItems, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodGroupSyncIterRelease, methodPolicy{replayUnsafe: true, ackOnly: true}},
		{W6MethodGwPrepareConnection, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodVServersDelVServer, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodVServersMoveVServer, methodPolicy{replayUnsafe: true, rawDecode: true}},
		{W6MethodVServers2GetStatistic, methodPolicy{}},
		{W6MethodVServers2GetStatistic2, methodPolicy{}},
	}
	for _, tc := range checks {
		got, ok := policies[tc.method]
		if !ok {
			t.Errorf("missing policy for %s", tc.method)
			continue
		}
		if got != tc.want {
			t.Errorf("policy[%s] = %+v, want %+v", tc.method, got, tc.want)
		}
	}
}

func TestW6BuildersValidationAndShapes(t *testing.T) {
	cases := []struct {
		name    string
		fn      func() (map[string]any, error)
		wantErr bool
		wantKey string
		wantVal any
	}{
		{
			name:    "GetScObjectAcl valid",
			fn:      func() (map[string]any, error) { return W6BuildGetScObjectAcl(0, 1) },
			wantKey: "nObjType",
			wantVal: 1,
		},
		{
			name:    "GetScObjectAcl rejects zero objType",
			fn:      func() (map[string]any, error) { return W6BuildGetScObjectAcl(0, 0) },
			wantErr: true,
		},
		{
			name:    "GetScVServerAcl rejects zero id",
			fn:      func() (map[string]any, error) { return W6BuildGetScVServerAcl(0) },
			wantErr: true,
		},
		{
			name:    "GetRole rejects empty fields",
			fn:      func() (map[string]any, error) { return W6BuildGetRole(1, nil) },
			wantErr: true,
		},
		{
			name:    "GetRole uses pFieldsToReturn",
			fn:      func() (map[string]any, error) { return W6BuildGetRole(1, []string{"name"}) },
			wantKey: "pFieldsToReturn",
		},
		{
			name:    "GetTrustee rejects empty field name",
			fn:      func() (map[string]any, error) { return W6BuildGetTrustee(2, []string{" "}) },
			wantErr: true,
		},
		{
			name:    "FindRoles valid",
			fn:      func() (map[string]any, error) { return W6BuildFindRoles("", []string{"name"}, nil, 60) },
			wantKey: "lMaxLifeTime",
			wantVal: 60,
		},
		{
			name:    "FindTrustees rejects empty fields",
			fn:      func() (map[string]any, error) { return W6BuildFindTrustees("", []string{}, nil, 60) },
			wantErr: true,
		},
		{
			name:    "GetUsers rejects zero userID",
			fn:      func() (map[string]any, error) { return W6BuildGetUsers(0, 0) },
			wantErr: true,
		},
		{
			name:    "GetUsers accepts -1 and 0",
			fn:      func() (map[string]any, error) { return W6BuildGetUsers(-1, 0) },
			wantKey: "lUserId",
			wantVal: -1,
		},
		{
			name:    "LoadPerUserData2 plain string binUserId",
			fn:      func() (map[string]any, error) { return W6BuildLoadPerUserData2(2, "", 0) },
			wantKey: "binUserId",
			wantVal: "",
		},
		{
			name:    "LoadPerUserData2 rejects negative userID",
			fn:      func() (map[string]any, error) { return W6BuildLoadPerUserData2(-1, "", 0) },
			wantErr: true,
		},
		{
			name:    "TrusteeIDRequest emits plain int64",
			fn:      func() (map[string]any, error) { return W6BuildTrusteeIDRequest(844424930131970) },
			wantKey: "llTrusteeId",
			wantVal: int64(844424930131970),
		},
		{
			name:    "AddUserToTotpRequrementExceptions valid",
			fn:      func() (map[string]any, error) { return W6BuildAddUserToTotpRequrementExceptions(42, true) },
			wantKey: "bInExceptions",
			wantVal: true,
		},
		{
			name: "PrepareTunnelConnection rejects out-of-range port",
			fn: func() (map[string]any, error) {
				return W6BuildPrepareTunnelConnection([]map[string]any{{"a": 1}}, "host", 70000)
			},
			wantErr: true,
		},
		{
			name:    "GetVServerStatistic rejects -1",
			fn:      func() (map[string]any, error) { return W6BuildGetVServerStatistic(-1) },
			wantErr: true,
		},
		{
			name:    "GetVServerStatistic allows 0",
			fn:      func() (map[string]any, error) { return W6BuildGetVServerStatistic(0) },
			wantKey: "lVsId",
			wantVal: 0,
		},
		{
			name:    "GetVServerStatistic2 allows -1",
			fn:      func() (map[string]any, error) { return W6BuildGetVServerStatistic2(-1, 30) },
			wantKey: "nMaxAgentInactivityDays",
			wantVal: 30,
		},
		{
			name:    "GetVServerStatistic2 rejects negative days",
			fn:      func() (map[string]any, error) { return W6BuildGetVServerStatistic2(0, -1) },
			wantErr: true,
		},
		{
			name:    "GroupSyncIterGetNext rejects zero count",
			fn:      func() (map[string]any, error) { return W6BuildGroupSyncIterGetNext("iter-1", 0) },
			wantErr: true,
		},
		{
			name:    "GroupSyncIterRelease rejects empty iterator",
			fn:      func() (map[string]any, error) { return W6BuildGroupSyncIterRelease("  ") },
			wantErr: true,
		},
		{
			name: "FindSlaveServers valid",
			fn: func() (map[string]any, error) {
				return W6BuildFindSlaveServers("", []string{"KLSRVH_SRV_ID"}, nil, nil, 60)
			},
			wantKey: "lMaxLifeTime",
			wantVal: 60,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.fn()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantKey != "" {
				val, ok := got[tc.wantKey]
				if !ok {
					t.Fatalf("missing key %q in %v", tc.wantKey, got)
				}
				if tc.wantVal != nil && val != tc.wantVal {
					t.Fatalf("key %q = %#v, want %#v", tc.wantKey, val, tc.wantVal)
				}
			}
		})
	}
}

func TestW6DecodersLiveWireShapes(t *testing.T) {
	t.Run("GetCurrentUserId", func(t *testing.T) {
		got, err := W6DecodeCurrentUser([]byte(`{"PxgRetVal": true, "lUserId": 2}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !got.OK || got.UserID != 2 {
			t.Fatalf("got %+v, want {OK:true UserID:2}", got)
		}
	})

	t.Run("GetCurrentUserId2", func(t *testing.T) {
		got, err := W6DecodeCurrentUserDetails([]byte(`{"binSystemId": null, "lUserId": 2, "nType": 0, "wstrDisplayName": "kscadmin"}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.UserID != 2 || got.Type != 0 || got.SystemID != nil || got.DisplayName != "kscadmin" {
			t.Fatalf("unexpected user details: %+v", got)
		}
	})

	t.Run("GetUsers", func(t *testing.T) {
		raw := jsontext.Value(`[
			{"type":"params","value":{
				"KLSPL_USER_DESCRIPTION":"",
				"KLSPL_USER_ENABLED":true,
				"KLSPL_USER_FULL_NAME":"Admin",
				"KLSPL_USER_ID":2,
				"KLSPL_USER_MAIL":"a@example.invalid",
				"KLSPL_USER_NAME":"kscadmin",
				"KLSPL_USER_PHONE":"",
				"KLSPL_USER_PWD_FORCE_CHANGE":false,
				"KLSPL_USER_PWD_START_TIME":{"type":"datetime","value":"2026-12-18T07:40:06Z"},
				"KLSPL_USER_REQUEST_PASSWORD":false,
				"KLSPL_USER_SERVICE":false,
				"KLSPL_USER_UIS":false
			}}
		]`)
		users, err := W6DecodeUsers(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(users) != 1 || users[0].ID != 2 || users[0].Name != "kscadmin" || !users[0].Enabled || users[0].PwdStartTime != "2026-12-18T07:40:06Z" {
			t.Fatalf("unexpected users: %+v", users)
		}
	})

	t.Run("GetScObjectAcl", func(t *testing.T) {
		body := []byte(`{
			"pAclParams": {
				"inherited": true,
				"allowed": [{
					"type":"params",
					"value":{
						"account":{"type":"params","value":{"bUserGloper":false,"bUserService":false,"dn":"ServiceNwcGroup","kscInternalUserId":1}},
						"inerasable":true,
						"permissions":[],
						"read_only":true
					}
				}],
				"denied": [],
				"roles": [{
					"type":"params",
					"value":{
						"account":{"type":"params","value":{"bUserGloper":true,"bUserService":false,"dn":"kscadmin","kscInternalUserId":2}},
						"inerasable":false,
						"read_only":false,
						"roles":["18ba84ff-034a-4bb6-98f8-fbbbb8b517e2"]
					}
				}]
			}
		}`)
		acl, err := W6DecodeObjectAcl(body)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !acl.Inherited || len(acl.Allowed) != 1 || len(acl.Roles) != 1 {
			t.Fatalf("unexpected acl counts: %+v", acl)
		}
		if acl.Allowed[0].Account.DN != "ServiceNwcGroup" || !acl.Allowed[0].ReadOnly {
			t.Fatalf("unexpected allowed entry: %+v", acl.Allowed[0])
		}
		if !acl.Roles[0].Account.IsGlobalOperator || acl.Roles[0].Roles[0] != "18ba84ff-034a-4bb6-98f8-fbbbb8b517e2" {
			t.Fatalf("unexpected role entry: %+v", acl.Roles[0])
		}
	})

	t.Run("GetAccessibleFuncAreas", func(t *testing.T) {
		areas, err := W6DecodeAccessibleFuncAreas([]byte(`{"pFuncAreasArray":["1093|1.0.0.0|FUNC_AREA_COMMON"]}`))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(areas) != 1 || areas[0] != "1093|1.0.0.0|FUNC_AREA_COMMON" {
			t.Fatalf("unexpected areas: %v", areas)
		}
	})

	t.Run("FindRoles / FindTrustees accessor", func(t *testing.T) {
		h, err := W6DecodeAccessorHandle([]byte(`{"PxgRetVal":28,"strAccessor":"ACC-1"}`))
		if err != nil || h.Count != 28 || h.Accessor != "ACC-1" {
			t.Fatalf("unexpected handle: %+v err=%v", h, err)
		}
	})

	t.Run("FindSlaveServers wstrIterator", func(t *testing.T) {
		h, err := W6DecodeSlaveServersHandle([]byte(`{"PxgRetVal":0,"wstrIterator":"ITER-1"}`))
		if err != nil || h.Count != 0 || h.Accessor != "ITER-1" {
			t.Fatalf("unexpected slave servers handle: %+v err=%v", h, err)
		}
		if _, err := W6DecodeSlaveServersHandle([]byte(`{"PxgRetVal":0,"strAccessor":"WRONG"}`)); err == nil {
			t.Fatal("expected error when wstrIterator is missing")
		}
	})

	t.Run("TotpGlobalSettings and capability", func(t *testing.T) {
		cfg, err := W6DecodeTotpGlobalConfig([]byte(`{"pSettings":{"TotpForbidConfigureMFA":false,"TotpIssuer":"ksc.localhost"}}`))
		if err != nil || cfg.ForbidConfigureMFA || cfg.Issuer != "ksc.localhost" {
			t.Fatalf("unexpected totp config: %+v err=%v", cfg, err)
		}
		capRes, err := W6DecodeTotpCapability([]byte(`{"PxgRetVal":true,"bLoggedInUsing2FA":false}`))
		if err != nil || !capRes.Allowed || capRes.LoggedInUsing2F {
			t.Fatalf("unexpected totp capability: %+v err=%v", capRes, err)
		}
	})

	t.Run("Gateway ticket, hybrid session, group sync, action guid", func(t *testing.T) {
		tk, err := W6DecodeGatewayAuthTicket([]byte(`{"wstrAuthKey":"dummy-ticket-value"}`))
		if err != nil || tk.AuthKey != "dummy-ticket-value" {
			t.Fatalf("unexpected ticket decode: err=%v", err)
		}
		hs, err := W6DecodeHybridGatewaySession(jsontext.Value(`"dummy-tsession"`))
		if err != nil || hs.TSessionID != "dummy-tsession" {
			t.Fatalf("unexpected hybrid session decode: err=%v", err)
		}
		page, err := W6DecodeGroupSyncPage([]byte(`{"PxgRetVal":2,"bEOF":true,"pData":[]}`))
		if err != nil || page.Count != 2 || !page.EOF {
			t.Fatalf("unexpected group sync page: %+v err=%v", page, err)
		}
		ag, err := W6DecodeActionGuid([]byte(`{"strActionGuid":"guid-123"}`))
		if err != nil || ag.ActionGUID != "guid-123" {
			t.Fatalf("unexpected action guid: %+v err=%v", ag, err)
		}
	})

	t.Run("VServerStatistic with KLVSRV_MOBILIES", func(t *testing.T) {
		raw := jsontext.Value(`{
			"KLVSRV_AGENTS":0,
			"KLVSRV_CREATED":{"type":"datetime","value":""},
			"KLVSRV_GROUPS":1,
			"KLVSRV_HOSTS":0,
			"KLVSRV_LICENSES":[],
			"KLVSRV_MDMIOS":0,
			"KLVSRV_MOBILIES":3,
			"KLVSRV_PRODUCTS":{"type":"params","value":null},
			"KLVSRV_PRODUCTS_2":{"type":"params","value":null},
			"KLVSRV_USERS":2
		}`)
		st, err := W6DecodeVServerStatistic(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if st.Groups != 1 || st.Users != 2 || st.Mobiles != 3 || st.Created != "" {
			t.Fatalf("unexpected stats: %+v", st)
		}
	})
}

func TestW6SecretRedaction(t *testing.T) {
	secrets := []string{
		"SUPER-OLD-PASS-123",
		"SUPER-NEW-PASS-456",
		"TOTP-CODE-999888",
		"GW-AUTH-KEY-SECRET",
		"HYBRID-TSESS-SECRET",
		"CERT-PRIVATE-MATERIAL",
		"USER-CREATE-PASS",
		"TOTP-SEED-SECRET",
		"TOTP-BEARER-TOKEN",
	}

	items := []any{
		W6PasswordChangeRequest{UserID: 2, OldPassword: secrets[0], NewPassword: secrets[1]},
		W6TotpCheckRequest{Key: secrets[2]},
		W6GatewayAuthTicket{AuthKey: secrets[3]},
		W6HybridGatewaySession{TSessionID: secrets[4]},
		W6ServerRegistration{DisplayName: "srv-2", GroupID: 0, CertificateB64: secrets[5], NetAddress: "10.0.0.2"},
		W6UserCredentials{Name: "alice", Password: secrets[6], Enabled: true},
		W6TotpSecretToken{Secret: secrets[7], Token: secrets[8]},
	}

	for _, item := range items {
		encoded, err := json.Marshal(item)
		if err != nil {
			t.Fatalf("marshal %T: %v", item, err)
		}
		s := fmt.Sprint(item)
		gs := fmt.Sprintf("%#v", item)
		for _, secret := range secrets {
			if strings.Contains(string(encoded), secret) {
				t.Errorf("%T leaked secret in JSON: %s", item, string(encoded))
			}
			if strings.Contains(s, secret) {
				t.Errorf("%T leaked secret in String(): %s", item, s)
			}
			if strings.Contains(gs, secret) {
				t.Errorf("%T leaked secret in GoString(): %s", item, gs)
			}
		}
		if !strings.Contains(s, "[REDACTED]") {
			t.Errorf("%T String() missing [REDACTED]: %s", item, s)
		}
	}
}
