package kscapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
	"time"
)

func w3BoolPtr(v bool) *bool    { return &v }
func w3StrPtr(v string) *string { return &v }

func TestW3PolicyMethodPoliciesCompleteness(t *testing.T) {
	policies := w3PolicyMethodPolicies()

	want := map[string]methodPolicy{
		// ExtAud (3)
		MethodExtAudGetRevision:        {rawDecode: true},
		MethodExtAudUpdateRevisionDesc: {replayUnsafe: true, ackOnly: true},
		MethodExtAudFinalDelete:        {replayUnsafe: true, ackOnly: true},

		// Policy (18)
		MethodPolicyAdd:                  {replayUnsafe: true},
		MethodPolicyUpdateData:           {replayUnsafe: true, ackOnly: true},
		MethodPolicyDelete:               {replayUnsafe: true, ackOnly: true},
		MethodPolicyCopyOrMove:           {replayUnsafe: true},
		MethodPolicyMakeActive:           {replayUnsafe: true},
		MethodPolicyMakeRoaming:          {replayUnsafe: true},
		MethodPolicySetOutbreak:          {replayUnsafe: true, ackOnly: true},
		MethodPolicyGetOutbreak:          {},
		MethodPolicyGetContents:          {replayUnsafe: true},
		MethodPolicyRevertToRevision:     {replayUnsafe: true, rawDecode: true},
		MethodPolicyGetForGroup:          {},
		MethodPolicyGetEffectiveForGroup: {},
		MethodPolicyGetData:              {},
		MethodPolicyExport:               {},
		MethodPolicyImport:               {replayUnsafe: true},
		MethodPolicyExport2:              {replayUnsafe: true},
		MethodPolicyImport2:              {replayUnsafe: true},
		MethodPolicyInitFileUpload:       {replayUnsafe: true},

		// PolicyProfiles (12)
		MethodProfileEnum:                 {},
		MethodProfileGet:                  {},
		MethodProfileAdd:                  {replayUnsafe: true},
		MethodProfileUpdate:               {replayUnsafe: true, ackOnly: true},
		MethodProfileRename:               {replayUnsafe: true, ackOnly: true},
		MethodProfileDelete:               {replayUnsafe: true, rawDecode: true},
		MethodProfileGetSettings:          {replayUnsafe: true},
		MethodProfileGetPriorities:        {},
		MethodProfilePutPriorities:        {replayUnsafe: true, ackOnly: true},
		MethodProfileGetEffectiveContents: {replayUnsafe: true},
		MethodProfileExport:               {},
		MethodProfileImport:               {replayUnsafe: true, rawDecode: true},

		// SrvSsRevision (4)
		MethodSrvSsRevisionOpen:        {replayUnsafe: true},
		MethodSrvSsRevisionClose:       {replayUnsafe: true, ackOnly: true},
		MethodSrvSsRevisionGetNames:    {replayUnsafe: true},
		MethodSrvSsRevisionReadSection: {replayUnsafe: true},

		// SsContents (12)
		MethodSsRead:          {replayUnsafe: true},
		MethodSsGetNames:      {replayUnsafe: true},
		MethodSsUpdate:        {replayUnsafe: true, ackOnly: true},
		MethodSsAdd:           {replayUnsafe: true, ackOnly: true},
		MethodSsReplace:       {replayUnsafe: true, ackOnly: true},
		MethodSsClear:         {replayUnsafe: true, ackOnly: true},
		MethodSsDelete:        {replayUnsafe: true, ackOnly: true},
		MethodSsCreateSection: {replayUnsafe: true, ackOnly: true},
		MethodSsDeleteSection: {replayUnsafe: true, ackOnly: true},
		MethodSsApply:         {replayUnsafe: true, ackOnly: true},
		MethodSsRelease:       {replayUnsafe: true, ackOnly: true},
		MethodSsApplyAsync:    {replayUnsafe: true},
	}

	if len(policies) != 49 {
		t.Fatalf("len(w3PolicyMethodPolicies()) = %d, want 49", len(policies))
	}
	if len(want) != 49 {
		t.Fatalf("len(want) = %d, want 49", len(want))
	}

	var replaySafe, replayUnsafe, ackOnly, rawDecode, allowNull int
	classCounts := map[string]int{}
	for method, wantPol := range want {
		gotPol, ok := policies[method]
		if !ok {
			t.Errorf("missing method %s", method)
			continue
		}
		if gotPol != wantPol {
			t.Errorf("policy[%s] = %+v, want %+v", method, gotPol, wantPol)
		}
		if !strings.HasPrefix(method, "/api/v1.0/") {
			t.Errorf("method %q missing /api/v1.0/ prefix", method)
		}
		cls, _, hasDot := strings.Cut(strings.TrimPrefix(method, "/api/v1.0/"), ".")
		if !hasDot {
			t.Errorf("method %q missing Class.Method separator", method)
		}
		classCounts[cls]++
		if gotPol.replayUnsafe {
			replayUnsafe++
		} else {
			replaySafe++
		}
		if gotPol.ackOnly {
			ackOnly++
		}
		if gotPol.rawDecode {
			rawDecode++
		}
		if gotPol.allowNull {
			allowNull++
		}
	}

	wantClassCounts := map[string]int{
		"ExtAud":         3,
		"Policy":         18,
		"PolicyProfiles": 12,
		"SrvSsRevision":  4,
		"SsContents":     12,
	}
	for cls, wantN := range wantClassCounts {
		if classCounts[cls] != wantN {
			t.Errorf("class %s count = %d, want %d", cls, classCounts[cls], wantN)
		}
	}
	if replaySafe != 10 || replayUnsafe != 39 || ackOnly != 18 || rawDecode != 4 || allowNull != 0 {
		t.Errorf("summary counts = safe:%d unsafe:%d ack:%d raw:%d null:%d, want 10/39/18/4/0",
			replaySafe, replayUnsafe, ackOnly, rawDecode, allowNull)
	}
	if MethodSsGetNames != "/api/v1.0/SsContents.SS_GetNames" {
		t.Errorf("MethodSsGetNames casing = %q, want uppercase SS_GetNames", MethodSsGetNames)
	}
}

func TestExtAudObjectTypeValid(t *testing.T) {
	cases := []struct {
		t    ExtAudObjectType
		want bool
	}{
		{ExtAudObjectNone, false},
		{ExtAudObjectPolicy, true},
		{ExtAudObjectTask, true},
		{ExtAudObjectPackage, true},
		{ExtAudObjectServer, true},
		{ExtAudObjectVirtualServer, true},
		{ExtAudObjectUser, true},
		{ExtAudObjectSecurityGroup, true},
		{ExtAudObjectAdminGroup, true},
		{ExtAudObjectType(9), false},
		{ExtAudObjectType(-1), false},
	}
	for _, tc := range cases {
		if got := tc.t.Valid(); got != tc.want {
			t.Errorf("ExtAudObjectType(%d).Valid() = %v, want %v", tc.t, got, tc.want)
		}
	}
}

func TestExtAudBuildersAndDecoder(t *testing.T) {
	t.Run("GetRevision", func(t *testing.T) {
		cases := []struct {
			name    string
			id      int64
			objType ExtAudObjectType
			rev     int64
			wantErr bool
		}{
			{"valid group", 0, ExtAudObjectAdminGroup, 1, false},
			{"valid policy", 42, ExtAudObjectPolicy, 3, false},
			{"negative id", -1, ExtAudObjectPolicy, 1, true},
			{"type zero", 0, ExtAudObjectNone, 1, true},
			{"type 99", 0, ExtAudObjectType(99), 1, true},
			{"rev zero", 0, ExtAudObjectAdminGroup, 0, true},
			{"rev overflow", 0, ExtAudObjectAdminGroup, 1 << 32, true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildExtAudGetRevisionRequest(tc.id, tc.objType, tc.rev)
				if (err != nil) != tc.wantErr {
					t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
				}
				if tc.wantErr {
					return
				}
				if req["nObjId"] != tc.id || req["nObjType"] != int(tc.objType) || req["nObjRevision"] != tc.rev {
					t.Fatalf("unexpected req: %#v", req)
				}
			})
		}
	})

	t.Run("UpdateRevisionDesc", func(t *testing.T) {
		req, err := BuildExtAudUpdateRevisionDescRequest(10, ExtAudObjectPolicy, 2, "updated desc")
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if req["wstrNewDescription"] != "updated desc" {
			t.Fatalf("unexpected description: %#v", req)
		}
		if _, err := BuildExtAudUpdateRevisionDescRequest(10, ExtAudObjectNone, 2, "x"); err == nil {
			t.Fatal("expected error for invalid object type")
		}
	})

	t.Run("FinalDelete", func(t *testing.T) {
		if _, err := BuildExtAudFinalDeleteRequest(nil); err == nil {
			t.Fatal("expected error for empty slice")
		}
		tooMany := make([]ExtAudObjectRef, 101)
		for i := range tooMany {
			tooMany[i] = ExtAudObjectRef{ObjectID: int64(i), ObjectType: ExtAudObjectPolicy}
		}
		if _, err := BuildExtAudFinalDeleteRequest(tooMany); err == nil {
			t.Fatal("expected error for >100 objects")
		}
		if _, err := BuildExtAudFinalDeleteRequest([]ExtAudObjectRef{{ObjectID: -1, ObjectType: ExtAudObjectPolicy}}); err == nil {
			t.Fatal("expected error for negative ObjectID")
		}
		if _, err := BuildExtAudFinalDeleteRequest([]ExtAudObjectRef{{ObjectID: 1, ObjectType: ExtAudObjectNone}}); err == nil {
			t.Fatal("expected error for invalid ObjectType")
		}
		req, err := BuildExtAudFinalDeleteRequest([]ExtAudObjectRef{{ObjectID: 5, ObjectType: ExtAudObjectPolicy}})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		arr, ok := req["arrObjects"].([]map[string]any)
		if !ok || len(arr) != 1 || arr[0]["type"] != "params" {
			t.Fatalf("unexpected arrObjects: %#v", req["arrObjects"])
		}
	})

	t.Run("DecodeGetRevision live shapes", func(t *testing.T) {
		liveGroup := []byte(`{"pObjParams":{"KLGRP_HlfForceChildren":false,"KLGRP_HlfInherited ":false,"name":"Managed devices","parentId":2,"grp_acl":{"type":"params","value":null}}}`)
		got, err := DecodeExtAudGetRevisionResponse(liveGroup)
		if err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if _, ok := got.Params["KLGRP_HlfInherited "]; !ok {
			t.Fatalf("expected vendor trailing-space key to be preserved: %#v", got.Params)
		}
		if string(got.Params["name"]) != `"Managed devices"` {
			t.Fatalf("unexpected name: %s", got.Params["name"])
		}

		badCases := [][]byte{
			[]byte(`{}`),
			[]byte(`{"PxgError":{"module":"KLSTD","code":1186,"subcode":0}}`),
			[]byte(`{"pObjParams":null}`),
			[]byte(`not json`),
		}
		for _, body := range badCases {
			if _, err := DecodeExtAudGetRevisionResponse(body); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodeExtAudGetRevisionResponse(%s) err = %v, want ErrMalformedResponse", body, err)
			}
		}
	})
}

func TestPolicyBuilders(t *testing.T) {
	t.Run("AddPolicy", func(t *testing.T) {
		req, err := BuildPolicyAddRequest(PolicyCreateInput{
			DisplayName:   "Lab Policy",
			Product:       "KESL",
			Version:       "12.0.0.0",
			GroupID:       0,
			Active:        w3BoolPtr(true),
			Roaming:       w3BoolPtr(false),
			AcceptParent:  w3BoolPtr(true),
			ForceChildren: w3BoolPtr(false),
			HideOnSlaves:  w3BoolPtr(false),
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		pd := req["pPolicyData"].(map[string]any)
		if pd[AttrPolicyDN] != "Lab Policy" || pd[AttrPolicyGroupID] != int64(0) || pd[AttrPolicyActive] != true {
			t.Fatalf("unexpected pPolicyData: %#v", pd)
		}
		for _, bad := range []PolicyCreateInput{
			{Product: "KESL", Version: "1", GroupID: 0},
			{DisplayName: "p", Version: "1", GroupID: 0},
			{DisplayName: "p", Product: "KESL", GroupID: 0},
			{DisplayName: "p", Product: "KESL", Version: "1", GroupID: -1},
		} {
			if _, err := BuildPolicyAddRequest(bad); err == nil {
				t.Errorf("expected error for %+v", bad)
			}
		}
	})

	t.Run("UpdatePolicyData", func(t *testing.T) {
		if _, err := BuildPolicyUpdateDataRequest(0, PolicyUpdateInput{Active: w3BoolPtr(true)}); err == nil {
			t.Fatal("expected error for policyID 0")
		}
		if _, err := BuildPolicyUpdateDataRequest(1, PolicyUpdateInput{}); err == nil {
			t.Fatal("expected error for empty update")
		}
		if _, err := BuildPolicyUpdateDataRequest(1, PolicyUpdateInput{DisplayName: w3StrPtr("  ")}); err == nil {
			t.Fatal("expected error for blank display name")
		}
		req, err := BuildPolicyUpdateDataRequest(7, PolicyUpdateInput{
			DisplayName:   w3StrPtr("Renamed"),
			Active:        w3BoolPtr(false),
			Roaming:       w3BoolPtr(true),
			AcceptParent:  w3BoolPtr(false),
			ForceChildren: w3BoolPtr(true),
			HideOnSlaves:  w3BoolPtr(true),
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if req["nPolicy"] != int64(7) {
			t.Fatalf("unexpected nPolicy: %#v", req["nPolicy"])
		}
	})

	t.Run("Delete MakeActive MakeRoaming GetData Export Export2", func(t *testing.T) {
		if _, err := BuildPolicyDeleteRequest(0); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyDeleteRequest(3); err != nil || r["nPolicy"] != int64(3) {
			t.Fatalf("Delete = %#v, %v", r, err)
		}
		if _, err := BuildPolicyMakeActiveRequest(0, true); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyMakeActiveRequest(3, false); err != nil || r["nPolicy"] != int64(3) || r["bActive"] != false {
			t.Fatalf("MakeActive = %#v, %v", r, err)
		}
		if _, err := BuildPolicyMakeRoamingRequest(0); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyMakeRoamingRequest(3); err != nil || r["nPolicy"] != int64(3) {
			t.Fatalf("MakeRoaming = %#v, %v", r, err)
		}
		if _, err := BuildPolicyGetDataRequest(0); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyGetDataRequest(3); err != nil || r["nPolicy"] != int64(3) {
			t.Fatalf("GetData = %#v, %v", r, err)
		}
		if _, err := BuildPolicyExportRequest(0); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyExportRequest(3); err != nil || r["lPolicy"] != int64(3) {
			t.Fatalf("Export = %#v, %v", r, err)
		}
		if _, err := BuildPolicyExport2Request(0); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildPolicyExport2Request(3); err != nil || r["lPolicy"] != int64(3) {
			t.Fatalf("Export2 = %#v, %v", r, err)
		}
	})

	t.Run("CopyOrMovePolicy", func(t *testing.T) {
		if _, err := BuildPolicyCopyOrMoveRequest(0, 1, false, PolicyCopyOptions{}); err == nil {
			t.Fatal("expected error for policyID 0")
		}
		if _, err := BuildPolicyCopyOrMoveRequest(1, -1, false, PolicyCopyOptions{}); err == nil {
			t.Fatal("expected error for groupID -1")
		}
		if _, err := BuildPolicyCopyOrMoveRequest(1, 2, false, PolicyCopyOptions{DisplayName: w3StrPtr("")}); err == nil {
			t.Fatal("expected error for empty DisplayName")
		}
		req, err := BuildPolicyCopyOrMoveRequest(5, 2, true, PolicyCopyOptions{DisplayName: w3StrPtr("Copy"), Active: w3BoolPtr(false)})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if req["nPolicy"] != int64(5) || req["nNewGroupId"] != int64(2) || req["bDeleteOrigin"] != true {
			t.Fatalf("unexpected req: %#v", req)
		}
	})

	t.Run("Outbreak and zero-arg builders", func(t *testing.T) {
		if r := BuildPolicyGetOutbreakRequest(); len(r) != 0 {
			t.Fatalf("GetOutbreak = %#v, want empty", r)
		}
		if r := BuildPolicyInitFileUploadRequest(); len(r) != 0 {
			t.Fatalf("InitFileUpload = %#v, want empty", r)
		}
		if _, err := BuildPolicySetOutbreakRequest([]OutbreakPolicy{{PolicyID: 0, Mask: 1}}); err == nil {
			t.Fatal("expected error for policyID 0")
		}
		if _, err := BuildPolicySetOutbreakRequest([]OutbreakPolicy{{PolicyID: 1, Mask: -1}}); err == nil {
			t.Fatal("expected error for negative mask")
		}
		req, err := BuildPolicySetOutbreakRequest([]OutbreakPolicy{{PolicyID: 9, Mask: OutbreakMaskFileSystem | OutbreakMaskPerimeter}})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		pData := req["pData"].(map[string]any)
		arr := pData[AttrPolicyOutbreakList].([]map[string]any)
		if len(arr) != 1 || arr[0]["type"] != "params" {
			t.Fatalf("unexpected outbreak payload: %#v", req)
		}
	})

	t.Run("GetContents Revert GroupLists Import Import2", func(t *testing.T) {
		if _, err := BuildPolicyGetContentsRequest(0, 1, 0, false); err == nil {
			t.Fatal("expected error for policyID 0")
		}
		if _, err := BuildPolicyGetContentsRequest(1, -1, 0, false); err == nil {
			t.Fatal("expected error for negative revision")
		}
		if _, err := BuildPolicyGetContentsRequest(1, 0, -1, false); err == nil {
			t.Fatal("expected error for negative lifetime")
		}
		if r, err := BuildPolicyGetContentsRequest(2, 5, 60000, true); err != nil || r["nRevisionId"] != int64(5) || r["bUseApplyAsync"] != true {
			t.Fatalf("GetContents = %#v, %v", r, err)
		}

		if _, err := BuildPolicyRevertToRevisionRequest(2, 0); err == nil {
			t.Fatal("expected error for rev 0 on RevertPolicyToRevision")
		}
		if r, err := BuildPolicyRevertToRevisionRequest(2, 4); err != nil || r["nPolicy"] != int64(2) || r["nRevisionId"] != int64(4) {
			t.Fatalf("Revert = %#v, %v", r, err)
		}

		if _, err := BuildPolicyGetForGroupRequest(-1); err == nil {
			t.Fatal("expected error for group -1")
		}
		if r, err := BuildPolicyGetForGroupRequest(0); err != nil || r["nGroupId"] != int64(0) {
			t.Fatalf("GetForGroup = %#v, %v", r, err)
		}
		if _, err := BuildPolicyGetEffectiveForGroupRequest(-1); err == nil {
			t.Fatal("expected error for group -1")
		}
		if r, err := BuildPolicyGetEffectiveForGroupRequest(0); err != nil || r["nGroupId"] != int64(0) {
			t.Fatalf("GetEffectiveForGroup = %#v, %v", r, err)
		}

		if _, err := BuildPolicyImportRequest(-1, []byte("x")); err == nil {
			t.Fatal("expected error for group -1")
		}
		if _, err := BuildPolicyImportRequest(0, nil); err == nil {
			t.Fatal("expected error for empty data")
		}
		imp, err := BuildPolicyImportRequest(0, []byte("pol"))
		if err != nil || imp["lGroup"] != int64(0) {
			t.Fatalf("Import = %#v, %v", imp, err)
		}
		pData := imp["pData"].(map[string]any)
		if pData["type"] != "binary" || pData["value"] != base64.StdEncoding.EncodeToString([]byte("pol")) {
			t.Fatalf("unexpected binary payload: %#v", pData)
		}

		if _, err := BuildPolicyImport2Request("", 0, false); err == nil {
			t.Fatal("expected error for empty url")
		}
		if _, err := BuildPolicyImport2Request("https://ksc/upload/1", -1, false); err == nil {
			t.Fatal("expected error for group -1")
		}
		if r, err := BuildPolicyImport2Request("https://ksc/upload/1", 0, true); err != nil || r["bImportAsInactive"] != true {
			t.Fatalf("Import2 = %#v, %v", r, err)
		}
	})
}

func TestProfileAndSettingsBuilders(t *testing.T) {
	longName := strings.Repeat("a", 101)

	t.Run("PolicyProfiles all 12", func(t *testing.T) {
		if _, err := BuildProfileEnumRequest(0, 1); err == nil {
			t.Fatal("expected error")
		}
		if _, err := BuildProfileEnumRequest(1, -1); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildProfileEnumRequest(1, 2); err != nil || r["nPolicy"] != int64(1) || r["nRevision"] != int64(2) {
			t.Fatalf("Enum = %#v, %v", r, err)
		}
		if _, err := BuildProfileGetRequest(1, 2, longName); err == nil {
			t.Fatal("expected error for >100 char name")
		}
		if r, err := BuildProfileGetRequest(1, 2, "branch"); err != nil || r["szwName"] != "branch" {
			t.Fatalf("Get = %#v, %v", r, err)
		}
		if _, err := BuildProfileAddRequest(1, "branch", map[string]any{AttrProfileEnabled: true}, 0, false); err == nil {
			t.Fatal("expected error for missing EXPRESSION")
		}
		if _, err := BuildProfileAddRequest(1, "branch", map[string]any{AttrProfileExpression: nil}, -1, false); err == nil {
			t.Fatal("expected error for negative lifetime")
		}
		if r, err := BuildProfileAddRequest(1, "branch", map[string]any{AttrProfileExpression: nil}, 5000, true); err != nil || r["bUseApplyAsync"] != true {
			t.Fatalf("Add = %#v, %v", r, err)
		}
		if _, err := BuildProfileUpdateRequest(1, "branch", nil); err == nil {
			t.Fatal("expected error for empty attrs")
		}
		if r, err := BuildProfileUpdateRequest(1, "branch", map[string]any{AttrProfileEnabled: false}); err != nil || r["szwName"] != "branch" {
			t.Fatalf("Update = %#v, %v", r, err)
		}
		if _, err := BuildProfileRenameRequest(1, "", "new"); err == nil {
			t.Fatal("expected error for empty existingName")
		}
		if _, err := BuildProfileRenameRequest(1, "old", longName); err == nil {
			t.Fatal("expected error for long newName")
		}
		if r, err := BuildProfileRenameRequest(1, "old", "new"); err != nil || r["szwExistingName"] != "old" || r["szwNewName"] != "new" {
			t.Fatalf("Rename = %#v, %v", r, err)
		}
		if _, err := BuildProfileDeleteRequest(1, ""); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildProfileDeleteRequest(1, "old"); err != nil || r["szwName"] != "old" {
			t.Fatalf("Delete = %#v, %v", r, err)
		}
		if _, err := BuildProfileGetSettingsRequest(1, 2, "branch", -1, false); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildProfileGetSettingsRequest(1, 2, "branch", 1000, true); err != nil || r["nLifeTime"] != int64(1000) {
			t.Fatalf("GetSettings = %#v, %v", r, err)
		}
		if r, err := BuildProfileGetPrioritiesRequest(1, 2); err != nil || r["nRevision"] != int64(2) {
			t.Fatalf("GetPriorities = %#v, %v", r, err)
		}
		if _, err := BuildProfilePutPrioritiesRequest(1, []string{"a", "a"}); err == nil {
			t.Fatal("expected duplicate error")
		}
		if _, err := BuildProfilePutPrioritiesRequest(1, []string{""}); err == nil {
			t.Fatal("expected empty name error")
		}
		if r, err := BuildProfilePutPrioritiesRequest(1, []string{"p1", "p2"}); err != nil || len(r["pArrayOfNames"].([]string)) != 2 {
			t.Fatalf("PutPriorities = %#v, %v", r, err)
		}
		if _, err := BuildProfileGetEffectiveContentsRequest(1, "", 0); err == nil {
			t.Fatal("expected error for empty hostID")
		}
		if _, err := BuildProfileGetEffectiveContentsRequest(1, "host-1", -1); err == nil {
			t.Fatal("expected error for negative lifetime")
		}
		if r, err := BuildProfileGetEffectiveContentsRequest(1, "host-1", 30000); err != nil || r["szwHostId"] != "host-1" {
			t.Fatalf("GetEffective = %#v, %v", r, err)
		}
		if _, err := BuildProfileExportRequest(0, "p1"); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildProfileExportRequest(4, "p1"); err != nil || r["lPolicy"] != int64(4) {
			t.Fatalf("Export = %#v, %v", r, err)
		}
		if _, err := BuildProfileImportRequest(4, nil); err == nil {
			t.Fatal("expected error for empty data")
		}
		if r, err := BuildProfileImportRequest(4, []byte("prof")); err != nil || r["lPolicy"] != int64(4) {
			t.Fatalf("Import = %#v, %v", r, err)
		}
	})

	t.Run("SrvSsRevision all 4", func(t *testing.T) {
		if _, err := BuildSrvSsRevisionOpenRequest(-1, 0, ""); err == nil {
			t.Fatal("expected error for negative vserver")
		}
		if _, err := BuildSrvSsRevisionOpenRequest(0, -1, ""); err == nil {
			t.Fatal("expected error for negative rev")
		}
		if _, err := BuildSrvSsRevisionOpenRequest(0, 0, "BAD"); err == nil {
			t.Fatal("expected error for unsupported szwType")
		}
		r, err := BuildSrvSsRevisionOpenRequest(0, 0, "")
		if err != nil || r["szwType"] != SrvSsTypeSettings {
			t.Fatalf("Open = %#v, %v", r, err)
		}
		if _, err := BuildSrvSsRevisionCloseRequest(""); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSrvSsRevisionCloseRequest("h1"); err != nil || r["szwId"] != "h1" {
			t.Fatalf("Close = %#v, %v", r, err)
		}
		if _, err := BuildSrvSsRevisionGetNamesRequest("", "p", "v"); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSrvSsRevisionGetNamesRequest("h1", "", ""); err != nil || len(r) != 1 {
			t.Fatalf("GetNames(id only) = %#v, %v", r, err)
		}
		if r, err := BuildSrvSsRevisionGetNamesRequest("h1", "prod", "1.0"); err != nil || r["product"] != "prod" || r["version"] != "1.0" {
			t.Fatalf("GetNames = %#v, %v", r, err)
		}
		if _, err := BuildSrvSsRevisionReadSectionRequest(SrvSsRevisionSectionRef{ID: "h1", Product: "p", Version: "v"}); err == nil {
			t.Fatal("expected error for missing section")
		}
		if r, err := BuildSrvSsRevisionReadSectionRequest(SrvSsRevisionSectionRef{ID: "h1", Product: "p", Version: "v", Section: "s"}); err != nil || r["section"] != "s" {
			t.Fatalf("ReadSection = %#v, %v", r, err)
		}
	})

	t.Run("SsContents all 12", func(t *testing.T) {
		ref := SsContentsSectionRef{ID: "ss1", Product: "KESL", Version: "12.0.0.0", Section: "Settings"}
		badRef := SsContentsSectionRef{ID: "ss1", Product: "KESL", Version: "12.0.0.0"}

		if _, err := BuildSsReadRequest(badRef); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSsReadRequest(ref); err != nil || r["wstrID"] != "ss1" || r["wstrSection"] != "Settings" {
			t.Fatalf("SsRead = %#v, %v", r, err)
		}
		if _, err := BuildSsGetNamesRequest("", "", ""); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSsGetNamesRequest("ss1", "", ""); err != nil || len(r) != 1 {
			t.Fatalf("SS_GetNames(id only) = %#v, %v", r, err)
		}
		if r, err := BuildSsGetNamesRequest("ss1", "KESL", "12"); err != nil || r["wstrProduct"] != "KESL" || r["wstrVersion"] != "12" {
			t.Fatalf("SS_GetNames = %#v, %v", r, err)
		}
		for _, fn := range []func(SsContentsSectionRef, map[string]any) (map[string]any, error){
			BuildSsUpdateRequest, BuildSsAddRequest, BuildSsReplaceRequest, BuildSsClearRequest,
		} {
			if _, err := fn(ref, nil); err == nil {
				t.Fatal("expected error for nil data")
			}
			r, err := fn(ref, map[string]any{"k": 1})
			if err != nil || r["pNewData"] == nil {
				t.Fatalf("unexpected mutation req: %#v, %v", r, err)
			}
		}
		if _, err := BuildSsDeleteRequest(ref, nil); err == nil {
			t.Fatal("expected error for nil pData")
		}
		if r, err := BuildSsDeleteRequest(ref, map[string]any{"k": true}); err != nil || r["pData"] == nil {
			t.Fatalf("Delete = %#v, %v", r, err)
		}
		if _, err := BuildSsCreateSectionRequest(badRef); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSsCreateSectionRequest(ref); err != nil || r["wstrSection"] != "Settings" {
			t.Fatalf("CreateSection = %#v, %v", r, err)
		}
		if _, err := BuildSsDeleteSectionRequest(badRef); err == nil {
			t.Fatal("expected error")
		}
		if r, err := BuildSsDeleteSectionRequest(ref); err != nil || r["wstrSection"] != "Settings" {
			t.Fatalf("DeleteSection = %#v, %v", r, err)
		}
		for _, fn := range []func(string) (map[string]any, error){
			BuildSsApplyRequest, BuildSsReleaseRequest, BuildSsApplyAsyncRequest,
		} {
			if _, err := fn(" "); err == nil {
				t.Fatal("expected error for blank wstrID")
			}
			if r, err := fn("ss1"); err != nil || r["wstrID"] != "ss1" {
				t.Fatalf("handle op = %#v, %v", r, err)
			}
		}
	})
}

func TestW3Decoders(t *testing.T) {
	t.Run("scalar decoders", func(t *testing.T) {
		if id, err := DecodePolicyIDResult(jsontext.Value(`42`)); err != nil || id != 42 {
			t.Fatalf("DecodePolicyIDResult = %d, %v", id, err)
		}
		if id, err := DecodePolicyIDResult(jsontext.Value(`{"type":"long","value":9}`)); err != nil || id != 9 {
			t.Fatalf("DecodePolicyIDResult(long) = %d, %v", id, err)
		}
		for _, bad := range []string{``, `0`, `-1`, `"x"`, `null`} {
			if _, err := DecodePolicyIDResult(jsontext.Value(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodePolicyIDResult(%s) err = %v", bad, err)
			}
		}

		if b, err := DecodePolicyBoolResult(jsontext.Value(`true`)); err != nil || !b {
			t.Fatalf("DecodePolicyBoolResult(true) = %v, %v", b, err)
		}
		if b, err := DecodePolicyBoolResult(jsontext.Value(`false`)); err != nil || b {
			t.Fatalf("DecodePolicyBoolResult(false) = %v, %v", b, err)
		}
		for _, bad := range []string{``, `null`, `1`, `"true"`} {
			if _, err := DecodePolicyBoolResult(jsontext.Value(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodePolicyBoolResult(%s) err = %v", bad, err)
			}
		}

		if s, err := DecodePolicyStringResult(jsontext.Value(`"ss-handle"`)); err != nil || s != "ss-handle" {
			t.Fatalf("DecodePolicyStringResult = %q, %v", s, err)
		}
		for _, bad := range []string{``, `""`, `null`, `123`} {
			if _, err := DecodePolicyStringResult(jsontext.Value(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodePolicyStringResult(%s) err = %v", bad, err)
			}
		}
	})

	t.Run("PolicyData and PolicyList", func(t *testing.T) {
		list, err := DecodePolicyList(jsontext.Value(`[]`))
		if err != nil || len(list) != 0 {
			t.Fatalf("empty list = %#v, %v", list, err)
		}
		item := jsontext.Value(`{"type":"params","value":{"KLPOL_ID":12,"KLPOL_DN":"Base","KLPOL_PRODUCT":"KESL","KLPOL_VERSION":"12.0.0.0","KLPOL_GROUP_ID":0,"KLPOL_CREATED":{"type":"datetime","value":"2026-12-26T05:00:00Z"},"KLPOL_MODIFIED":"2026-12-26T05:05:00Z","KLPOL_ACTIVE":true,"KLPOL_ROAMING":false,"KLPOL_ACCEPT_PARENT":true,"KLPOL_FORCE_DISTRIB2CHILDREN":true,"KLPOL_FORCED":false,"KLPOL_INHERITED":true,"KLPOL_GSYN_ID":7,"KLPOL_GROUP_NAME":"Managed devices","KLPOL_VS_NAME":"","KLPOL_PROFILES_NUM":2,"KLPOL_HIDE_ON_SLAVES":false}}`)
		got, err := DecodePolicyData(item)
		if err != nil {
			t.Fatalf("DecodePolicyData: %v", err)
		}
		if got.ID != 12 || got.DisplayName != "Base" || got.Product != "KESL" || !got.HasGroupID || got.GroupID != 0 {
			t.Fatalf("unexpected PolicyData: %+v", got)
		}
		if !got.HasCreated || !got.Created.Equal(time.Date(2026, 12, 26, 5, 0, 0, 0, time.UTC)) {
			t.Fatalf("unexpected Created: %v (%v)", got.Created, got.HasCreated)
		}
		if !got.HasActive || !got.Active || !got.HasInherited || !got.Inherited || got.ProfilesNum != 2 || got.GsynID != 7 {
			t.Fatalf("unexpected flags/counts: %+v", got)
		}
		wrappedList := jsontext.Value(`[` + string(item) + `]`)
		gotList, err := DecodePolicyList(wrappedList)
		if err != nil || len(gotList) != 1 || gotList[0].ID != 12 {
			t.Fatalf("DecodePolicyList = %#v, %v", gotList, err)
		}
		if _, err := DecodePolicyList(jsontext.Value(`{}`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected ErrMalformedResponse for object")
		}
		if _, err := DecodePolicyData(jsontext.Value(`{"KLPOL_DN":"no-id"}`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected ErrMalformedResponse for missing KLPOL_ID")
		}
	})

	t.Run("OutbreakPolicies", func(t *testing.T) {
		empty, err := DecodeOutbreakPolicies(jsontext.Value(`{"KLPOL_POL_OUTBREAK":[]}`))
		if err != nil || len(empty) != 0 {
			t.Fatalf("empty outbreak = %#v, %v", empty, err)
		}
		pop, err := DecodeOutbreakPolicies(jsontext.Value(`{"KLPOL_POL_OUTBREAK":[{"type":"params","value":{"KLPOL_ID":5,"KLPOL_OUTBREAK_MASK":3}}]}`))
		if err != nil || len(pop) != 1 || pop[0].PolicyID != 5 || pop[0].Mask != 3 {
			t.Fatalf("pop outbreak = %#v, %v", pop, err)
		}
		for _, bad := range []string{`{}`, `{"KLPOL_POL_OUTBREAK":{}}`, `{"KLPOL_POL_OUTBREAK":[{"KLPOL_ID":0,"KLPOL_OUTBREAK_MASK":1}]}`} {
			if _, err := DecodeOutbreakPolicies(jsontext.Value(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodeOutbreakPolicies(%s) err = %v", bad, err)
			}
		}
	})

	t.Run("PolicyBinaryBlob", func(t *testing.T) {
		want := []byte("policy-bytes")
		enc := base64.StdEncoding.EncodeToString(want)
		b1, err := DecodePolicyBinaryBlob(jsontext.Value(`"` + enc + `"`))
		if err != nil || !bytes.Equal(b1, want) {
			t.Fatalf("bare blob = %q, %v", b1, err)
		}
		b2, err := DecodePolicyBinaryBlob(jsontext.Value(`{"type":"binary","value":"` + enc + `"}`))
		if err != nil || !bytes.Equal(b2, want) {
			t.Fatalf("wrapped blob = %q, %v", b2, err)
		}
		for _, bad := range []string{``, `null`, `123`, `{"type":"params","value":"AA=="}`, `"not-base64!!!"`} {
			if _, err := DecodePolicyBinaryBlob(jsontext.Value(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodePolicyBinaryBlob(%s) err = %v", bad, err)
			}
		}
	})

	t.Run("raw out-param envelopes", func(t *testing.T) {
		rev, err := DecodePolicyNewRevisionResponse([]byte(`{"nNewRevision":17}`))
		if err != nil || rev.NewRevision != 17 {
			t.Fatalf("DecodePolicyNewRevisionResponse = %+v, %v", rev, err)
		}
		for _, bad := range []string{`{}`, `{"nNewRevision":-1}`, `{"PxgError":{"module":"KLSTD","code":1186,"subcode":0}}`} {
			if _, err := DecodePolicyNewRevisionResponse([]byte(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodePolicyNewRevisionResponse(%s) err = %v", bad, err)
			}
		}

		imp, err := DecodeProfileImportResponse([]byte(`{"PxgRetVal":"branch","nNewRevision":9}`))
		if err != nil || imp.ProfileName != "branch" || imp.NewRevision != 9 {
			t.Fatalf("DecodeProfileImportResponse = %+v, %v", imp, err)
		}
		for _, bad := range []string{`{"PxgRetVal":"branch"}`, `{"nNewRevision":9}`, `{"PxgError":{"module":"KLSTD","code":1184,"subcode":0}}`} {
			if _, err := DecodeProfileImportResponse([]byte(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DecodeProfileImportResponse(%s) err = %v", bad, err)
			}
		}
	})

	t.Run("ProfileAttrs Enum StringList SectionParams ApplyAsyncRevision", func(t *testing.T) {
		enumRaw := jsontext.Value(`{"branch":{"type":"params","value":{"KLSSPOL_PRF_ENABLED":{"KLPRSS_Val":true,"KLPRSS_Mnd":false},"KLSSPOL_PRF_PROTECTED":false,"EXPRESSION":{"KLPRSS_Val":[{"type":"params","value":{}}]}}}}`)
		entries, err := DecodeProfileEnum(enumRaw)
		if err != nil || len(entries) != 1 {
			t.Fatalf("DecodeProfileEnum = %#v, %v", entries, err)
		}
		if entries[0].Name != "branch" || !entries[0].Attrs.HasEnabled || !entries[0].Attrs.Enabled || !entries[0].Attrs.HasProtected || entries[0].Attrs.Protected || len(entries[0].Attrs.Expression) == 0 {
			t.Fatalf("unexpected profile entry: %+v", entries[0])
		}

		names, err := DecodeStringListResult(jsontext.Value(`["s1","s2"]`))
		if err != nil || len(names) != 2 || names[1] != "s2" {
			t.Fatalf("DecodeStringListResult = %#v, %v", names, err)
		}
		if _, err := DecodeStringListResult(jsontext.Value(`"oops"`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatal("expected ErrMalformedResponse")
		}

		sec, err := DecodeSectionParamsResult(jsontext.Value(`{"type":"params","value":{"a":1}}`))
		if err != nil || string(sec["a"]) != "1" {
			t.Fatalf("DecodeSectionParamsResult = %#v, %v", sec, err)
		}

		if rev, ok, err := DecodeApplyAsyncRevision(jsontext.Value(`{}`)); err != nil || ok || rev != 0 {
			t.Fatalf("empty ApplyAsyncRevision = %d, %v, %v", rev, ok, err)
		}
		if rev, ok, err := DecodeApplyAsyncRevision(jsontext.Value(`{"KLEXTAUD_OBJ_REVISION":14}`)); err != nil || !ok || rev != 14 {
			t.Fatalf("populated ApplyAsyncRevision = %d, %v, %v", rev, ok, err)
		}
		if _, _, err := DecodeApplyAsyncRevision(jsontext.Value(`{"KLEXTAUD_OBJ_REVISION":"bad"}`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatal("expected ErrMalformedResponse")
		}

		// Sanity check that every builder result marshals cleanly with encoding/json/v2.
		p, err := BuildPolicyAddRequest(PolicyCreateInput{DisplayName: "P", Product: "KESL", Version: "12", GroupID: 0})
		if err != nil {
			t.Fatalf("BuildPolicyAddRequest: %v", err)
		}
		if _, err := json.Marshal(p); err != nil {
			t.Fatalf("marshal failed: %v", err)
		}
	})
}
