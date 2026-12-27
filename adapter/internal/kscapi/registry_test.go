package kscapi

import "testing"

func TestMethodRegistryCoversBaseAndExtended(t *testing.T) {
	cases := []struct {
		method       string
		replayUnsafe bool
		ackOnly      bool
		rawDecode    bool
		allowNull    bool
	}{
		{MethodGroupIdGroups, false, false, false, false},
		{MethodRemoveGroup, true, false, false, true},
		{MethodUpdateGroup, true, true, false, false},
		{MethodGetHostTags, false, false, false, false},
		{MethodGetHostsTags, false, false, false, false},
		{MethodTagRuleGet, false, false, false, true},
		{MethodTagRuleList, false, false, false, true},
		{MethodTagRuleExecute, true, false, true, false},
		{MethodCustomParamsGetSettings, false, false, true, false},
		{MethodCustomParamsSetSettings, true, true, false, false},
		{MethodHostMoveGetRules, false, false, false, true},
		{MethodHostMoveAddRule, true, false, false, false},
		{MethodScanGetDiapason, false, false, false, false},
		{MethodScanGetDiapasons, true, false, false, false},
		{MethodNlaGetNetworksList, false, false, true, false},
		{MethodNlaGetNetworkInfo, false, false, true, false},
		{MethodSubnetCreate, true, false, false, false},
		{MethodAdHostsFindAdGroups, true, false, true, false},
		{MethodGetHWInvObject, false, false, true, false},
		{MethodEnumDynColumns, false, false, true, false},
		{MethodGetProcessingRules, false, false, true, false},
		{MethodGetSrvCompetitorIniFileInfoList, false, false, false, false},
		{MethodGetDeviceKeys3, false, false, true, false},
		{MethodGetDevicesInfoForRemovedHosts, false, false, true, false},
	}
	for _, tc := range cases {
		p, ok := lookupMethodPolicy(tc.method)
		if !ok {
			t.Fatalf("method %q missing from registry", tc.method)
		}
		if p.replayUnsafe != tc.replayUnsafe || p.ackOnly != tc.ackOnly || p.rawDecode != tc.rawDecode || p.allowNull != tc.allowNull {
			t.Errorf("policy mismatch for %s: got %+v, want replayUnsafe=%v ackOnly=%v rawDecode=%v allowNull=%v",
				tc.method, p, tc.replayUnsafe, tc.ackOnly, tc.rawDecode, tc.allowNull)
		}
	}

	// Ensure bare ListTags is NEVER allowlisted (returns KLSTD 1194 live).
	if _, ok := lookupMethodPolicy("/api/v1.0/ListTags.GetAllTags"); ok {
		t.Fatal("bare ListTags must not be allowlisted")
	}
	// Ensure all 18 instance-qualified ListTags paths ARE allowlisted.
	for _, id := range []ListTagID{ListTagHosts, ListTagInventory, ListTagUmdmDevice} {
		for _, pathFn := range []func() (string, error){
			id.GetAllTagsPath, id.GetTagsPath, id.AddTagPath, id.SetTagsPath, id.DeleteTags2Path, id.RenameTagPath,
		} {
			path, err := pathFn()
			if err != nil {
				t.Fatalf("pathFn(%s): %v", id, err)
			}
			if _, ok := lookupMethodPolicy(path); !ok {
				t.Errorf("ListTags path %q missing from registry", path)
			}
		}
	}
	// Unknown method must remain denied.
	if _, ok := lookupMethodPolicy("/api/v1.0/NoSuchClass.NoSuchMethod"); ok {
		t.Fatal("unknown method must not be allowlisted")
	}
}

func TestResourceUnavailableRecognizesKLDPE1186(t *testing.T) {
	err := &TransportError{
		Method:   MethodGetDeviceKeys3,
		PxgError: &PxgError{Module: "KLDPE", Code: 1186},
	}
	if !err.ResourceUnavailable() {
		t.Fatal("expected KLDPE 1186 on GetDeviceKeys3 to be ResourceUnavailable")
	}
}
