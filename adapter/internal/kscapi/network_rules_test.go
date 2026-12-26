package kscapi

import (
	"encoding/json/v2"
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func boolPtr(b bool) *bool    { return &b }
func u32Ptr(u uint32) *uint32 { return &u }

func TestNetworkRulesMethodConstants(t *testing.T) {
	methods := []string{
		MethodHostMoveAddRule,
		MethodHostMoveUpdateRule,
		MethodHostMoveUpdateRules,
		MethodHostMoveDeleteRule,
		MethodHostMoveSetRulesOrder,
		MethodHostMoveGetRule,
		MethodHostMoveGetRules,
		MethodHostMoveExecuteRulesNow,
		MethodScanAddDiapason,
		MethodScanUpdateDiapason,
		MethodScanRemoveDiapason,
		MethodScanGetDiapason,
		MethodScanGetDiapasons,
		MethodScanNotifyDpnsTask,
		MethodNlaAddNetwork,
		MethodNlaSetNetworkInfo,
		MethodNlaGetNetworkInfo,
		MethodNlaGetNetworksList,
		MethodNlaDeleteNetwork,
		MethodSubnetCreate,
		MethodSubnetModify,
		MethodSubnetDelete,
		MethodAdHostsGetChildComputers,
		MethodAdHostsGetChildOUs,
		MethodAdHostsGetOU,
		MethodAdHostsUpdateOU,
		MethodAdHostsFindAdGroups,
		MethodAdHostsGetChildComputer,
		MethodAdHostsAddOU,
		MethodAdHostsRemoveOU,
	}
	if len(methods) != 30 {
		t.Fatalf("expected 30 methods, got %d", len(methods))
	}
	seen := make(map[string]struct{}, len(methods))
	for _, m := range methods {
		if !strings.HasPrefix(m, "/api/v1.0/") {
			t.Errorf("method %q missing /api/v1.0/ prefix", m)
		}
		if _, dup := seen[m]; dup {
			t.Errorf("duplicate method constant %q", m)
		}
		seen[m] = struct{}{}
	}
}

func TestIPv4AndCIDREncoding(t *testing.T) {
	docNet := netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 0, 2, 0}), 24)
	docHost := netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 0, 2, 42}), 24)
	docSingle := netip.PrefixFrom(netip.AddrFrom4([4]byte{198, 51, 100, 7}), 32)
	allZeros := netip.PrefixFrom(netip.AddrFrom4([4]byte{0, 0, 0, 0}), 0)
	v6Prefix := netip.MustParsePrefix("2001:db8::/32")

	tests := []struct {
		name       string
		prefix     netip.Prefix
		wantSubnet netip.Addr
		wantMask   uint32
		wantErr    bool
	}{
		{name: "slash24", prefix: docNet, wantSubnet: netip.AddrFrom4([4]byte{192, 0, 2, 0}), wantMask: 16777215},
		{name: "slash24_hostbits", prefix: docHost, wantSubnet: netip.AddrFrom4([4]byte{192, 0, 2, 0}), wantMask: 16777215},
		{name: "slash32", prefix: docSingle, wantSubnet: netip.AddrFrom4([4]byte{198, 51, 100, 7}), wantMask: 0xffffffff},
		{name: "slash0", prefix: allZeros, wantSubnet: netip.AddrFrom4([4]byte{0, 0, 0, 0}), wantMask: 0},
		{name: "ipv6_rejected", prefix: v6Prefix, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			subnet, mask, err := EncodeCIDR(tc.prefix)
			if tc.wantErr {
				if !errors.Is(err, ErrMalformedResponse) {
					t.Fatalf("expected ErrMalformedResponse, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if mask != tc.wantMask {
				t.Fatalf("mask = %d, want %d", mask, tc.wantMask)
			}
			if got := DecodeIPv4LittleEndian(subnet); got != tc.wantSubnet {
				t.Fatalf("subnet = %v, want %v", got, tc.wantSubnet)
			}
		})
	}

	if _, err := EncodeIPv4LittleEndian(netip.MustParseAddr("2001:db8::1")); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected IPv6 EncodeIPv4LittleEndian error, got %v", err)
	}
}

func TestHostMoveRuleBuilders(t *testing.T) {
	t.Run("GetRules_valid_and_empty", func(t *testing.T) {
		req, err := BuildHostMoveGetRulesRequest(DefaultHostMoveRuleFields)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if _, ok := req["pFields"]; !ok {
			t.Fatalf("missing pFields key: %v", req)
		}
		if _, err := BuildHostMoveGetRulesRequest(nil); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected error on empty fields, got %v", err)
		}
	})

	t.Run("GetRule_and_DeleteRule_validation", func(t *testing.T) {
		for _, bad := range []int{0, -1} {
			if _, err := BuildHostMoveGetRuleRequest(bad); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("GetRule(%d) want error, got %v", bad, err)
			}
			if _, err := BuildHostMoveDeleteRuleRequest(bad); !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("DeleteRule(%d) want error, got %v", bad, err)
			}
		}
		req, err := BuildHostMoveGetRuleRequest(7)
		if err != nil || req["nRule"] != 7 {
			t.Fatalf("GetRule(7) = %v, %v", req, err)
		}
	})

	t.Run("AddRule_table", func(t *testing.T) {
		valid := HostMoveRuleInput{
			Name:    strPtr("Move lab hosts"),
			GroupID: intPtr(1),
			Options: intPtr(0),
			Query:   strPtr(`(KLHST_WKS_FROM_UNASSIGNED <> 0)`),
			Enabled: boolPtr(true),
			Custom:  map[string]any{"comment": "test"},
		}
		tests := []struct {
			name    string
			in      HostMoveRuleInput
			wantErr bool
		}{
			{name: "valid", in: valid},
			{name: "missing_name", in: HostMoveRuleInput{GroupID: intPtr(1), Options: intPtr(0), Query: strPtr("q")}, wantErr: true},
			{name: "missing_group", in: HostMoveRuleInput{Name: strPtr("r"), Options: intPtr(0), Query: strPtr("q")}, wantErr: true},
			{name: "missing_options", in: HostMoveRuleInput{Name: strPtr("r"), GroupID: intPtr(1), Query: strPtr("q")}, wantErr: true},
			{name: "missing_query", in: HostMoveRuleInput{Name: strPtr("r"), GroupID: intPtr(1), Options: intPtr(0)}, wantErr: true},
			{name: "bad_options", in: HostMoveRuleInput{Name: strPtr("r"), GroupID: intPtr(1), Options: intPtr(3), Query: strPtr("q")}, wantErr: true},
			{name: "bad_type", in: HostMoveRuleInput{Name: strPtr("r"), GroupID: intPtr(1), Options: intPtr(0), Query: strPtr("q"), Type: intPtr(4)}, wantErr: true},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildHostMoveAddRuleRequest(tc.in)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("expected ErrMalformedResponse, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected err: %v", err)
				}
				info, ok := req["pRuleInfo"].(map[string]any)
				if !ok || info[AttrMoveRuleName] != "Move lab hosts" {
					t.Fatalf("unexpected pRuleInfo: %#v", req)
				}
				custom, ok := info[AttrMoveRuleCustom].(map[string]any)
				if !ok || custom["type"] != "params" {
					t.Fatalf("expected wrapped params for custom, got %#v", info[AttrMoveRuleCustom])
				}
			})
		}
	})

	t.Run("UpdateRule_UpdateRules_SetOrder_Execute", func(t *testing.T) {
		if _, err := BuildHostMoveUpdateRuleRequest(1, HostMoveRuleInput{}); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected empty update error, got %v", err)
		}
		if _, err := BuildHostMoveUpdateRulesRequest([]HostMoveRuleInput{{Name: strPtr("x")}}); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected missing ID error in UpdateRules, got %v", err)
		}
		req, err := BuildHostMoveUpdateRulesRequest([]HostMoveRuleInput{{ID: intPtr(2), Enabled: boolPtr(false)}})
		if err != nil {
			t.Fatalf("UpdateRules unexpected err: %v", err)
		}
		if _, ok := req["pRulesInfo"]; !ok {
			t.Fatalf("missing pRulesInfo: %#v", req)
		}
		if _, err := BuildHostMoveSetRulesOrderRequest([]int{1, 1}); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected duplicate ID error, got %v", err)
		}
		if _, err := BuildHostMoveExecuteRulesNowRequest(1, []int{2}, 2); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected bad options error, got %v", err)
		}
		execReq, err := BuildHostMoveExecuteRulesNowRequest(0, []int{2, 3}, 1)
		if err != nil || execReq["nGroupId"] != 0 || execReq["nOptions"] != 1 {
			t.Fatalf("ExecuteRulesNow unexpected: %#v, %v", execReq, err)
		}
	})
}

func TestHostMoveRuleDecoders(t *testing.T) {
	// Live KSC 17.0.0.3992 empty response: {"PxgRetVal": null}
	env, err := DecodeEnvelope([]byte(`{"PxgRetVal":null}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	rules, err := DecodeHostMoveRules(env)
	if err != nil || len(rules) != 0 {
		t.Fatalf("DecodeHostMoveRules(null) = %+v, %v", rules, err)
	}

	// Wrapped params array
	env, err = DecodeEnvelope([]byte(`{"PxgRetVal":[{"type":"params","value":{"KLHST_MR_ID":5,"KLHST_MR_Group":2,"KLHST_MR_DN":"Rule A","KLHST_MR_Enabled":true,"KLHST_MR_AutoDelete":false,"KLHST_MR_Options":1,"KLHST_MR_Type":0,"KLHST_MR_Query":"q"}}]}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	rules, err = DecodeHostMoveRules(env)
	if err != nil || len(rules) != 1 || *rules[0].ID != 5 || *rules[0].Name != "Rule A" || !*rules[0].Enabled {
		t.Fatalf("DecodeHostMoveRules(wrapped) = %+v, %v", rules, err)
	}

	// Single rule plain object
	env, err = DecodeEnvelope([]byte(`{"PxgRetVal":{"KLHST_MR_ID":9,"KLHST_MR_DN":"Single"}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	rule, err := DecodeHostMoveRule(env)
	if err != nil || *rule.ID != 9 || *rule.Name != "Single" {
		t.Fatalf("DecodeHostMoveRule = %+v, %v", rule, err)
	}

	// Action GUID
	env, err = DecodeEnvelope([]byte(`{"strActionGuid":"abc-123"}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	guid, err := DecodeActionGUID(env)
	if err != nil || guid != "abc-123" {
		t.Fatalf("DecodeActionGUID = %q, %v", guid, err)
	}
}

func TestScanDiapasonBuildersAndDecoders(t *testing.T) {
	subnet, mask, err := EncodeCIDR(netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 0, 2, 0}), 24))
	if err != nil {
		t.Fatalf("EncodeCIDR: %v", err)
	}

	t.Run("builders", func(t *testing.T) {
		if _, err := BuildScanGetDiapasonsRequest(DefaultDiapasonFields, 0); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected lifetime 0 error, got %v", err)
		}
		if _, err := BuildScanGetDiapasonsRequest(DefaultDiapasonFields, 7201); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected lifetime 7201 error, got %v", err)
		}
		if _, err := BuildScanGetDiapasonRequest(1, nil); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected empty fields error, got %v", err)
		}
		req, err := BuildScanAddDiapasonRequest(ScanDiapasonInput{
			Name:        strPtr("Docnet"),
			LifetimeSec: intPtr(86400),
			ScanEnabled: boolPtr(true),
			Intervals:   []ScanInterval{{IsSubnet: true, MaskOrLow: mask, SubnetOrHi: subnet}},
		})
		if err != nil {
			t.Fatalf("BuildScanAddDiapasonRequest: %v", err)
		}
		raw, err := json.Marshal(req)
		if err != nil || !strings.Contains(string(raw), `"KLDPNS_IL_MASKORLOW":16777215`) {
			t.Fatalf("unexpected encoded diapason: %s (err=%v)", raw, err)
		}
		// Host bits set must fail.
		badIP, _ := EncodeIPv4LittleEndian(netip.AddrFrom4([4]byte{192, 0, 2, 5}))
		if _, err := BuildScanAddDiapasonRequest(ScanDiapasonInput{
			Name:        strPtr("Bad"),
			LifetimeSec: intPtr(3600),
			ScanEnabled: boolPtr(false),
			Intervals:   []ScanInterval{{IsSubnet: true, MaskOrLow: mask, SubnetOrHi: badIP}},
		}); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected host bits error, got %v", err)
		}
		if _, err := BuildScanRemoveDiapasonRequest(0); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("expected remove id 0 error, got %v", err)
		}
		if len(BuildScanNotifyDpnsTaskRequest()) != 0 {
			t.Fatalf("NotifyDpnsTask must send empty object")
		}
	})

	t.Run("decoders_match_live_shapes", func(t *testing.T) {
		// GetDiapasons accessor in PxgRetVal
		accEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":"ACC1234567890123456789"}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		acc, err := DecodeRetValAccessor(accEnv)
		if err != nil || acc != "ACC1234567890123456789" {
			t.Fatalf("DecodeRetValAccessor = %q, %v", acc, err)
		}

		// GetItemsChunk without KLDPNS_ILS (matches live KSC 17.0.0.3992)
		chunkEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"KLDPNS_DN":"docnet","KLDPNS_ID":1,"KLDPNS_LF":86400,"KLDPNS_ScanEnabled":true}}]}}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		rows, err := DecodeScanDiapasonChunk(chunkEnv, 1)
		if err != nil || len(rows) != 1 || *rows[0].ID != 1 || rows[0].Intervals != nil {
			t.Fatalf("DecodeScanDiapasonChunk = %+v, %v", rows, err)
		}

		// GetDiapason with KLDPNS_ILS
		oneEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":{"KLDPNS_DN":"docnet","KLDPNS_ID":1,"KLDPNS_ILS":[{"type":"params","value":{"KLDPNS_IL_ISSUBNET":true,"KLDPNS_IL_MASKORLOW":16777215,"KLDPNS_IL_SUBNETORHI":11798464}}],"KLDPNS_LF":86400,"KLDPNS_ScanEnabled":true}}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		d, err := DecodeScanDiapason(oneEnv)
		if err != nil || len(d.Intervals) != 1 || !d.Intervals[0].IsSubnet || d.Intervals[0].MaskOrLow != 16777215 {
			t.Fatalf("DecodeScanDiapason = %+v, %v", d, err)
		}

		// AddDiapason with invalid overlapping interval
		addRes, err := DecodeAddDiapasonResponse([]byte(`{"PxgRetVal":0,"pInvalidIntervals":{"KLDPNS_ILS":[{"type":"params","value":{"KLDPNS_IL_ISSUBNET":true,"KLDPNS_IL_MASKORLOW":16777215,"KLDPNS_IL_SUBNETORHI":11798464}}]}}`))
		if err != nil || addRes.ID != 0 || len(addRes.InvalidIntervals) != 1 {
			t.Fatalf("DecodeAddDiapasonResponse = %+v, %v", addRes, err)
		}

		// UpdateDiapason live shape: {"pInvalidIntervals": {}, "PxgRetVal": true}
		updRes, err := DecodeUpdateDiapasonResponse([]byte(`{"pInvalidIntervals":{},"PxgRetVal":true}`))
		if err != nil || !updRes.Updated || len(updRes.InvalidIntervals) != 0 {
			t.Fatalf("DecodeUpdateDiapasonResponse = %+v, %v", updRes, err)
		}
	})
}

func TestNlaNetworksBuildersAndDecoders(t *testing.T) {
	if _, err := BuildNlaAddNetworkRequest("  "); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected empty name error, got %v", err)
	}
	if _, err := BuildNlaGetNetworkInfoRequest(0); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected id 0 error, got %v", err)
	}
	if _, err := BuildNlaDeleteNetworkRequest(-1); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected id -1 error, got %v", err)
	}
	setReq, err := BuildNlaSetNetworkInfoRequest(NlaNetworkInput{
		ID:           3,
		Name:         strPtr("HQ"),
		EnableAutoUA: boolPtr(true),
		Locations:    []string{"office-1"},
	})
	if err != nil {
		t.Fatalf("BuildNlaSetNetworkInfoRequest: %v", err)
	}
	if _, ok := setReq["pNetwork"]; !ok {
		t.Fatalf("missing pNetwork: %#v", setReq)
	}

	// Live empty list shape: {"pNetworks": null}
	list, err := DecodeNlaNetworksList([]byte(`{"pNetworks":null}`))
	if err != nil || len(list) != 0 {
		t.Fatalf("DecodeNlaNetworksList(null) = %+v, %v", list, err)
	}
	// Populated list
	list, err = DecodeNlaNetworksList([]byte(`{"pNetworks":[{"type":"params","value":{"NLANTWK_NETWORK_ID":3,"NLANTWK_NETWORK_NAME":"HQ","NLANTWK_ENABLE_AUTOUA":true,"NLANTWK_NETWORK_LOCATIONS":["office-1"]}}]}`))
	if err != nil || len(list) != 1 || list[0].ID != 3 || list[0].Name != "HQ" || len(list[0].Locations) != 1 {
		t.Fatalf("DecodeNlaNetworksList(populated) = %+v, %v", list, err)
	}
	// Live missing network shape: {"pNetwork": null}
	n, found, err := DecodeNlaNetworkInfo([]byte(`{"pNetwork":null}`))
	if err != nil || found || n != nil {
		t.Fatalf("DecodeNlaNetworkInfo(null) = %v, %v, %v", n, found, err)
	}
	// Found network
	n, found, err = DecodeNlaNetworkInfo([]byte(`{"pNetwork":{"NLANTWK_NETWORK_ID":3,"NLANTWK_NETWORK_NAME":"HQ"}}`))
	if err != nil || !found || n == nil || n.ID != 3 {
		t.Fatalf("DecodeNlaNetworkInfo(found) = %+v, %v, %v", n, found, err)
	}
}

func TestSubnetMasksBuildersAndDecoders(t *testing.T) {
	subnet, mask, err := EncodeCIDR(netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 0, 2, 0}), 24))
	if err != nil {
		t.Fatalf("EncodeCIDR: %v", err)
	}
	nonContigMask, _ := EncodeIPv4LittleEndian(netip.MustParseAddr("255.0.255.0"))

	tests := []struct {
		name    string
		s       SubnetSettings
		wantErr bool
	}{
		{name: "valid", s: SubnetSettings{IPAddress: u32Ptr(subnet), Mask: u32Ptr(mask), Name: strPtr("DocNet"), Comment: strPtr("lab")}},
		{name: "missing_name", s: SubnetSettings{IPAddress: u32Ptr(subnet), Mask: u32Ptr(mask)}, wantErr: true},
		{name: "name_too_long", s: SubnetSettings{IPAddress: u32Ptr(subnet), Mask: u32Ptr(mask), Name: strPtr(strings.Repeat("a", 101))}, wantErr: true},
		{name: "non_contiguous_mask", s: SubnetSettings{IPAddress: u32Ptr(0), Mask: u32Ptr(nonContigMask), Name: strPtr("Bad")}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, err := BuildSubnetCreateRequest(tc.s)
			if tc.wantErr {
				if !errors.Is(err, ErrMalformedResponse) {
					t.Fatalf("expected error, got %v", err)
				}
				return
			}
			if err != nil || req["pSubnetSettings"] == nil {
				t.Fatalf("BuildSubnetCreateRequest = %#v, %v", req, err)
			}
		})
	}
	if _, err := BuildSubnetModifyRequest(subnet, mask, SubnetSettings{}); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected empty modify error, got %v", err)
	}
	if _, err := BuildSubnetDeleteRequest(subnet, nonContigMask); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected bad mask delete error, got %v", err)
	}
	env, err := DecodeEnvelope([]byte(`{"PxgRetVal":""}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	name, err := DecodeSubnetName(env)
	if err != nil || name != "" {
		t.Fatalf("DecodeSubnetName(empty) = %q, %v", name, err)
	}
}

func TestAdHostsBuildersAndDecoders(t *testing.T) {
	// Live quirk: adhst_enable_ad_scan must be rejected in GetChildOUs.
	if _, err := BuildAdHostsGetChildOUsRequest(0, []string{AttrAdEnableScan}, 60); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected adhst_enable_ad_scan rejection in GetChildOUs, got %v", err)
	}
	if _, err := BuildAdHostsGetChildOUsRequest(0, DefaultAdChildOUFields, 60); err != nil {
		t.Fatalf("DefaultAdChildOUFields should pass: %v", err)
	}
	if _, err := BuildAdHostsGetChildComputersRequest(0, []string{AttrAdID}, 0); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected lifetime 0 error, got %v", err)
	}
	if _, err := BuildAdHostsGetChildComputerRequest(0, []string{AttrAdID}); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected idAdhst 0 error, got %v", err)
	}
	if _, err := BuildAdHostsUpdateOURequest(1, 2); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected invalid enableAdScan error, got %v", err)
	}
	if _, err := BuildAdHostsAddOURequest("", ""); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected empty objectGUID error, got %v", err)
	}
	if _, err := BuildAdHostsRemoveOURequest(" "); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected empty objectGUID error, got %v", err)
	}
	findReq, err := BuildAdHostsFindAdGroupsRequest(DefaultAdGroupFields, []AdGroupOrderField{{Name: AttrAdGroupID, Asc: true}}, intPtr(7), 60)
	if err != nil {
		t.Fatalf("BuildAdHostsFindAdGroupsRequest: %v", err)
	}
	if opts := findReq["pOptions"].(map[string]any); opts[AttrAdID] != 7 {
		t.Fatalf("expected pOptions.adhst_id=7, got %#v", opts)
	}

	// Live root GetOU(0) response with boolean adhst_enable_ad_scan.
	ouEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":{"adhst_childSubunitsNum":0,"adhst_enable_ad_scan":true,"adhst_hostsNum":0,"adhst_id":0,"adhst_idComputer":"$root"}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	ou, err := DecodeAdOU(ouEnv)
	if err != nil || ou.ID == nil || *ou.ID != 0 || *ou.ObjectName != "$root" || ou.EnableAdScan == nil || !*ou.EnableAdScan {
		t.Fatalf("DecodeAdOU(bool) = %+v, %v", ou, err)
	}
	// Portability: integer 0/1 also decodes cleanly.
	ouIntEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":{"adhst_id":2,"adhst_enable_ad_scan":0}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	ouInt, err := DecodeAdOU(ouIntEnv)
	if err != nil || ouInt.EnableAdScan == nil || *ouInt.EnableAdScan {
		t.Fatalf("DecodeAdOU(int) = %+v, %v", ouInt, err)
	}

	// Live FindAdGroups dual response with count=0 and allocated wstrIterator.
	iter, err := DecodeAdGroupIterator([]byte(`{"wstrIterator":"0123456789abcdef0123456789abcdef","PxgRetVal":0}`))
	if err != nil || iter.Count != 0 || len(iter.Accessor) != 32 {
		t.Fatalf("DecodeAdGroupIterator = %+v, %v", iter, err)
	}
	// AdGroup chunk decode.
	grpEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"adhst_adgroup_id":11,"adhst_adgroup_name":"Admins","adhst_adgroup_sam_name":"DOMAIN\\Admins","adhst_adgroup_distinguished_name":"CN=Admins,DC=example,DC=com"}}]}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	grps, err := DecodeAdGroupChunk(grpEnv, 1)
	if err != nil || len(grps) != 1 || *grps[0].ID != 11 || *grps[0].Name != "Admins" {
		t.Fatalf("DecodeAdGroupChunk = %+v, %v", grps, err)
	}
	// AdOU and AdComputer chunk decode.
	ouChunkEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"adhst_id":5,"adhst_idParent":0,"adhst_idComputer":"Servers"}}]}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	ous, err := DecodeAdOUChunk(ouChunkEnv, 1)
	if err != nil || len(ous) != 1 || *ous[0].ID != 5 {
		t.Fatalf("DecodeAdOUChunk = %+v, %v", ous, err)
	}
	compChunkEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"adhst_id":9,"adhst_idParent":5,"KLHST_WKS_HOSTNAME":"host-1","KLHST_WKS_DN":"HOST1"}}]}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	comps, err := DecodeAdComputerChunk(compChunkEnv, 1)
	if err != nil || len(comps) != 1 || *comps[0].HostName != "host-1" {
		t.Fatalf("DecodeAdComputerChunk = %+v, %v", comps, err)
	}
}

func TestObservedKSCErrorEnvelopes(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		module string
		code   int
	}{
		{name: "KLPAR_1044", body: `{"PxgError":{"module":"KLPAR","code":1044,"subcode":0}}`, module: "KLPAR", code: 1044},
		{name: "KLSTD_1186", body: `{"PxgError":{"module":"KLSTD","code":1186,"subcode":0}}`, module: "KLSTD", code: 1186},
		{name: "KLSTD_1187", body: `{"PxgError":{"module":"KLSTD","code":1187,"subcode":0}}`, module: "KLSTD", code: 1187},
		{name: "KLSTD_1194", body: `{"PxgError":{"module":"KLSTD","code":1194,"subcode":0}}`, module: "KLSTD", code: 1194},
		{name: "KLSTD_1199", body: `{"PxgError":{"module":"KLSTD","code":1199,"subcode":0}}`, module: "KLSTD", code: 1199},
		{name: "KLSTD_3100", body: `{"PxgError":{"module":"KLSTD","code":3100,"subcode":0}}`, module: "KLSTD", code: 3100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, err := DecodeEnvelope([]byte(tc.body))
			if err != nil || env.PxgError == nil {
				t.Fatalf("DecodeEnvelope(%s) = %+v, %v", tc.name, env, err)
			}
			if env.PxgError.Module != tc.module || env.PxgError.Code != tc.code {
				t.Fatalf("got %+v, want %s/%d", env.PxgError, tc.module, tc.code)
			}
		})
	}
}
