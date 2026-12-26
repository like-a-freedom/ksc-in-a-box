package kscapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"
)

func TestListTagsMethodPathAndAllPaths(t *testing.T) {
	tests := []struct {
		name    string
		listID  ListTagID
		method  string
		want    string
		wantErr bool
	}{
		{name: "hosts get all", listID: ListTagHosts, method: listTagsMethodGetAllTags, want: "/api/v1.0/HostsTags.ListTags.GetAllTags"},
		{name: "inventory set", listID: ListTagInventory, method: listTagsMethodSetTags, want: "/api/v1.0/InventoryTags.ListTags.SetTags"},
		{name: "umdm delete2", listID: ListTagUmdmDevice, method: listTagsMethodDeleteTags2, want: "/api/v1.0/UmdmDeviceTags.ListTags.DeleteTags2"},
		{name: "empty list id", listID: "", method: listTagsMethodGetAllTags, wantErr: true},
		{name: "unknown list id", listID: "NoSuchList", method: listTagsMethodGetAllTags, wantErr: true},
		{name: "unknown method", listID: ListTagHosts, method: "DeleteTags", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ListTagsMethodPath(tc.listID, tc.method)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got (%q, %v), want (%q, nil)", got, err, tc.want)
			}
		})
	}
	if all := AllListTagsMethodPaths(); len(all) != 18 {
		t.Fatalf("AllListTagsMethodPaths len = %d, want 18", len(all))
	}
}

func TestListTagsPathHelpers(t *testing.T) {
	id := ListTagHosts
	checks := []struct {
		fn   func() (string, error)
		want string
	}{
		{id.GetTagsPath, "/api/v1.0/HostsTags.ListTags.GetTags"},
		{id.SetTagsPath, "/api/v1.0/HostsTags.ListTags.SetTags"},
		{id.GetAllTagsPath, "/api/v1.0/HostsTags.ListTags.GetAllTags"},
		{id.AddTagPath, "/api/v1.0/HostsTags.ListTags.AddTag"},
		{id.DeleteTags2Path, "/api/v1.0/HostsTags.ListTags.DeleteTags2"},
		{id.RenameTagPath, "/api/v1.0/HostsTags.ListTags.RenameTag"},
	}
	for _, c := range checks {
		got, err := c.fn()
		if err != nil || got != c.want {
			t.Fatalf("got (%q, %v), want (%q, nil)", got, err, c.want)
		}
	}
}

func TestHostTagsRequestBuilders(t *testing.T) {
	if _, err := BuildGetHostTagsRequest(""); err == nil {
		t.Fatal("BuildGetHostTagsRequest accepted empty hostID")
	}
	got, err := BuildGetHostTagsRequest("host-1")
	if err != nil || got["szwHostId"] != "host-1" {
		t.Fatalf("BuildGetHostTagsRequest = (%+v, %v)", got, err)
	}
	if _, err := BuildGetHostsTagsRequest([]string{"ok", " "}); err == nil {
		t.Fatal("BuildGetHostsTagsRequest accepted blank hostID")
	}
	empty, err := BuildGetHostsTagsRequest([]string{})
	if err != nil {
		t.Fatalf("BuildGetHostsTagsRequest([]) err = %v", err)
	}
	if raw, _ := json.Marshal(empty); string(raw) != `{"pArrHostIds":[],"pParams":{}}` && string(raw) != `{"pParams":{},"pArrHostIds":[]}` {
		t.Fatalf("unexpected empty payload %s", raw)
	}
}

func TestDecodeHostTagsAndHostsTags(t *testing.T) {
	// Live-captured payloads from KSC Linux 17.0.0.3992.
	t.Run("GetHostTags manual", func(t *testing.T) {
		raw := jsontext.Value(`[{"type":"params","value":{"KLHST_TagValue":"tag-a"}},{"type":"params","value":{"KLHST_TagValue":"tag-b"}}]`)
		got, err := DecodeHostTags(raw)
		want := []HostTag{{Value: "tag-a"}, {Value: "tag-b"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got (%+v, %v), want (%+v, nil)", got, err, want)
		}
	})
	t.Run("GetHostTags rule flag", func(t *testing.T) {
		raw := jsontext.Value(`[{"type":"params","value":{"KLHST_IS_TAG_SET_BY_HOSTTAGRULE":true,"KLHST_TagValue":"rule-1"}}]`)
		got, err := DecodeHostTags(raw)
		want := []HostTag{{Value: "rule-1", SetByRule: true}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got (%+v, %v), want (%+v, nil)", got, err, want)
		}
	})
	t.Run("GetHostsTags rule flag", func(t *testing.T) {
		raw := jsontext.Value(`[{"type":"params","value":{"KLHST_HostID":"BEC46ACEF82C733F8532F206178DE359","KLHST_IS_TAG_SET_BY_HOSTTAGRULE":true,"KLHST_TagValue":"rule-1"}}]`)
		got, err := DecodeHostsTags(raw)
		want := []HostTagEntry{{HostID: "BEC46ACEF82C733F8532F206178DE359", Value: "rule-1", SetByRule: true}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got (%+v, %v), want (%+v, nil)", got, err, want)
		}
	})
	t.Run("GetHostsTags empty", func(t *testing.T) {
		got, err := DecodeHostsTags(jsontext.Value(`[]`))
		if err != nil || len(got) != 0 {
			t.Fatalf("got (%+v, %v), want empty", got, err)
		}
	})
	t.Run("GetHostTags rejects unwrapped object", func(t *testing.T) {
		if _, err := DecodeHostTags(jsontext.Value(`[{"KLHST_TagValue":"tag-a"}]`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("got err %v, want ErrMalformedResponse", err)
		}
	})
	t.Run("GetHostsTags rejects missing host id", func(t *testing.T) {
		if _, err := DecodeHostsTags(jsontext.Value(`[{"type":"params","value":{"KLHST_TagValue":"tag-a"}}]`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("got err %v, want ErrMalformedResponse", err)
		}
	})
}

func TestListTagsBuildersAndDecoders(t *testing.T) {
	incl := false
	req := BuildListGetAllTagsRequest(&incl)
	if p := req["pParams"].(map[string]any); p[AttrTagIncludeVS] != false {
		t.Fatalf("expected KLTAGS_INCLUDE_VS=false, got %+v", p)
	}
	if _, err := BuildListAddTagRequest(" "); err == nil {
		t.Fatal("BuildListAddTagRequest accepted blank tag")
	}
	if _, err := BuildListDeleteTags2Request([]string{"ok", ""}); err == nil {
		t.Fatal("BuildListDeleteTags2Request accepted blank tag")
	}
	if _, err := BuildListRenameTagRequest("a", ""); err == nil {
		t.Fatal("BuildListRenameTagRequest accepted blank newTag")
	}
	if _, err := BuildListGetTagsStringRequest(nil); err == nil {
		t.Fatal("BuildListGetTagsStringRequest accepted empty slice (KLSTD 1187 trap)")
	}
	if _, err := BuildListGetTagsIntRequest([]int{}); err == nil {
		t.Fatal("BuildListGetTagsIntRequest accepted empty slice (KLSTD 1187 trap)")
	}

	// SetTags must wrap both levels in {"type":"params","value":{...}}.
	setReq, err := BuildListSetTagsRequest(ListTagHosts, []ListItemTagMutation{
		{StringID: "HOST-1", Changes: []TagMutation{{Value: "tag-a", Set: true}, {Value: "tag-b", Set: false}}},
	}, true)
	if err != nil {
		t.Fatalf("BuildListSetTagsRequest err = %v", err)
	}
	encoded, err := json.Marshal(setReq)
	if err != nil {
		t.Fatalf("marshal SetTags: %v", err)
	}
	var parsed struct {
		Items []struct {
			Type  string `json:"type"`
			Value struct {
				ID   string `json:"KLTAGS_ITEM_ID"`
				Tags []struct {
					Type  string `json:"type"`
					Value struct {
						Val string `json:"KLTAGS_VALUE"`
						Set bool   `json:"KLTAGS_SET"`
					} `json:"value"`
				} `json:"KLTAGS_TAGS"`
			} `json:"value"`
		} `json:"pListItemsTags"`
		Params struct {
			FullReplace bool `json:"KLTAGS_FULL_REPLACE"`
		} `json:"pParams"`
	}
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		t.Fatalf("unmarshal SetTags: %v", err)
	}
	if len(parsed.Items) != 1 || parsed.Items[0].Type != "params" || parsed.Items[0].Value.ID != "HOST-1" ||
		len(parsed.Items[0].Value.Tags) != 2 || parsed.Items[0].Value.Tags[0].Type != "params" || !parsed.Params.FullReplace {
		t.Fatalf("unexpected SetTags wire shape: %s", encoded)
	}

	// Mismatched ID types for instance must fail.
	seven := 7
	if _, err := BuildListSetTagsRequest(ListTagHosts, []ListItemTagMutation{{IntID: &seven}}, false); err == nil {
		t.Fatal("HostsTags accepted IntID")
	}
	if _, err := BuildListSetTagsRequest(ListTagInventory, []ListItemTagMutation{{StringID: "HOST-1"}}, false); err == nil {
		t.Fatal("InventoryTags accepted StringID")
	}

	// Decoders.
	allTags, err := DecodeListAllTags(jsontext.Value(`["tag-a","tag-b"]`))
	if err != nil || !reflect.DeepEqual(allTags, []string{"tag-a", "tag-b"}) {
		t.Fatalf("DecodeListAllTags got (%+v, %v)", allTags, err)
	}
	hostTags, err := DecodeListTags(ListTagHosts, jsontext.Value(`[{"type":"params","value":{"KLTAGS_ITEM_ID":"HOST-1","KLTAGS_TAGS":["tag-b","tag-a"]}}]`))
	if err != nil || len(hostTags) != 1 || hostTags[0].StringID != "HOST-1" || !reflect.DeepEqual(hostTags[0].Tags, []string{"tag-b", "tag-a"}) {
		t.Fatalf("DecodeListTags(HostsTags) got (%+v, %v)", hostTags, err)
	}
	invTags, err := DecodeListTags(ListTagInventory, jsontext.Value(`[{"type":"params","value":{"KLTAGS_ITEM_ID":42,"KLTAGS_TAGS":["app-tag"]}}]`))
	if err != nil || len(invTags) != 1 || invTags[0].IntID == nil || *invTags[0].IntID != 42 {
		t.Fatalf("DecodeListTags(InventoryTags) got (%+v, %v)", invTags, err)
	}
	if _, err := DecodeListTags(ListTagHosts, jsontext.Value(`[{"type":"params","value":{"KLTAGS_ITEM_ID":42,"KLTAGS_TAGS":[]}}]`)); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected ErrMalformedResponse for int ID in HostsTags, got %v", err)
	}
}

func TestHostTagsRulesBuildersAndDecoders(t *testing.T) {
	if _, err := BuildTagRuleUpdateRequest(HostTagRuleInput{TagValue: "t", DisplayName: "d"}); err == nil {
		t.Fatal("UpdateRule accepted empty Query (live KLSTD 1187 trap)")
	}
	if _, err := BuildTagRuleUpdateRequest(HostTagRuleInput{TagValue: "t", Query: "(KLHST_WKS_STATUS = 1)"}); err == nil {
		t.Fatal("UpdateRule accepted empty DisplayName (live KLPAR 1044 trap)")
	}
	if _, err := BuildTagRuleUpdateRequest(HostTagRuleInput{DisplayName: "d", Query: "(KLHST_WKS_STATUS = 1)"}); err == nil {
		t.Fatal("UpdateRule accepted empty TagValue")
	}
	upd, err := BuildTagRuleUpdateRequest(HostTagRuleInput{
		TagValue:    "rule-1",
		DisplayName: "Rule One",
		Enabled:     false,
		Query:       "(KLHST_WKS_STATUS = 9999)",
		Custom:      map[string]any{"note": "probe"},
	})
	if err != nil {
		t.Fatalf("BuildTagRuleUpdateRequest err = %v", err)
	}
	custom := upd["pRuleInfo"].(map[string]any)[AttrTagRuleCustom].(map[string]any)
	if custom["type"] != "params" {
		t.Fatalf("KLHST_HTR_Custom must be params-wrapped, got %+v", custom)
	}

	// Null GetRules / GetRule observed live when empty / missing.
	if rules, err := DecodeHostTagRules(jsontext.Value(`null`)); err != nil || len(rules) != 0 {
		t.Fatalf("DecodeHostTagRules(null) got (%+v, %v)", rules, err)
	}
	if _, found, err := DecodeHostTagRule(jsontext.Value(`null`)); err != nil || found {
		t.Fatalf("DecodeHostTagRule(null) got (found=%v, err=%v)", found, err)
	}

	// Live-captured non-empty GetRules.
	liveRules := jsontext.Value(`{"KLHST_HTR_Rules":[{"type":"params","value":{"KLHST_HTR_Custom":{"type":"params","value":{"note":"probe"}},"KLHST_HTR_DN":"W1.4a probe rule","KLHST_HTR_Enabled":false,"KLHST_HTR_Query":"(KLHST_WKS_STATUS = 9999)","KLHST_HTR_TagValue":"w14a-rule-1"}}]}`)
	rules, err := DecodeHostTagRules(liveRules)
	if err != nil || len(rules) != 1 || rules[0].TagValue != "w14a-rule-1" || rules[0].Enabled == nil || *rules[0].Enabled {
		t.Fatalf("DecodeHostTagRules(live) got (%+v, %v)", rules, err)
	}
	if string(rules[0].Custom) != `{"note":"probe"}` {
		t.Fatalf("unexpected Custom %s", rules[0].Custom)
	}

	// ExecuteRule uses top-level wstrActionGuid.
	guid, err := DecodeExecuteRuleActionGUID([]byte(`{"wstrActionGuid":"501A7B390600A7D45F617DE27490BA15"}`))
	if err != nil || guid != "501A7B390600A7D45F617DE27490BA15" {
		t.Fatalf("DecodeExecuteRuleActionGUID got (%q, %v)", guid, err)
	}
	if _, err := DecodeExecuteRuleActionGUID([]byte(`{"strActionGuid":"wrong-key"}`)); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected ErrMalformedResponse for wrong key, got %v", err)
	}
	if _, err := DecodeExecuteRuleActionGUID([]byte(`{"PxgError":{"module":"KLSTD","code":1186,"subcode":0}}`)); err == nil {
		t.Fatal("expected error for PxgError envelope")
	} else {
		var te *TransportError
		if !errors.As(err, &te) || te.PxgError == nil || te.PxgError.Code != 1186 {
			t.Fatalf("expected TransportError with KLSTD 1186, got %v", err)
		}
	}
}

func TestCustomParamsBuildersAndDecoders(t *testing.T) {
	if _, err := BuildCustomParamsGetSettingsRequest(CustomParamOSType(0)); err == nil {
		t.Fatal("accepted invalid OS type 0")
	}
	if _, err := BuildCustomParamsGetValuesRequest(0); err == nil {
		t.Fatal("accepted deviceID 0")
	}
	if _, err := BuildCustomParamsSetValuesRequest(1, []CustomParamValue{{CustomParamID: 0}}); err == nil {
		t.Fatal("accepted custom_param_id 0")
	}
	setReq, err := BuildCustomParamsSetSettingsRequest(CustomParamOSTypeAndroid, CustomParamsSettings{Enabled: true, ControlModes: CustomParamControlBYOD}, []CustomParamDef{
		{Name: "dept", IsImportant: true, Type: CustomParamTypeText},
		{Name: "tier", Type: CustomParamTypeSelect, SelectOptions: []CustomParamOption{{Name: "gold", Priority: 1}}},
	})
	if err != nil {
		t.Fatalf("BuildCustomParamsSetSettingsRequest err = %v", err)
	}
	rawSet, _ := json.Marshal(setReq)
	var wire struct {
		OSType int `json:"nOsType"`
		Params []struct {
			Type string `json:"type"`
		} `json:"pParams"`
	}
	if err := json.Unmarshal(rawSet, &wire); err != nil || wire.OSType != 1 || len(wire.Params) != 2 || wire.Params[0].Type != "params" || wire.Params[1].Type != "params" {
		t.Fatalf("unexpected SetSettingsAndParams wire shape: %s (err=%v)", rawSet, err)
	}

	// Live baseline GetSettingsAndParams response (no PxgRetVal).
	cfg, err := DecodeCustomParamsSettingsAndParams([]byte(`{"pSettings":{"control_modes":0,"enabled":false},"pParams":[]}`))
	if err != nil || cfg.Settings.Enabled || cfg.Settings.ControlModes != 0 || len(cfg.Params) != 0 {
		t.Fatalf("DecodeCustomParamsSettingsAndParams(baseline) got (%+v, %v)", cfg, err)
	}

	// Non-empty synthetic response with select option.
	cfg2, err := DecodeCustomParamsSettingsAndParams([]byte(`{"pSettings":{"control_modes":3,"enabled":true},"pParams":[{"type":"params","value":{"id":7,"name":"tier","is_important":true,"type":1,"os_type":1,"select_options":[{"type":"params","value":{"id":11,"name":"gold","priority":1}}]}}]}`))
	if err != nil || len(cfg2.Params) != 1 || cfg2.Params[0].ID == nil || *cfg2.Params[0].ID != 7 ||
		len(cfg2.Params[0].SelectOptions) != 1 || cfg2.Params[0].SelectOptions[0].Name != "gold" {
		t.Fatalf("DecodeCustomParamsSettingsAndParams(select) got (%+v, %v)", cfg2, err)
	}

	// KLCUSTOMPARAMS 3206 error envelope.
	if _, err := DecodeCustomParamsSettingsAndParams([]byte(`{"PxgError":{"module":"KLCUSTOMPARAMS","code":3206,"subcode":0}}`)); err == nil {
		t.Fatal("expected error for KLCUSTOMPARAMS 3206")
	} else {
		var te *TransportError
		if !errors.As(err, &te) || te.PxgError == nil || te.PxgError.Module != "KLCUSTOMPARAMS" || te.PxgError.Code != 3206 {
			t.Fatalf("expected KLCUSTOMPARAMS 3206, got %v", err)
		}
	}

	vals, err := DecodeCustomParamValues(jsontext.Value(`[{"type":"params","value":{"custom_param_id":7,"text_value":"eng","select_option_id":-1}}]`))
	wantVals := []CustomParamValue{{CustomParamID: 7, TextValue: "eng", SelectOptionID: -1}}
	if err != nil || !reflect.DeepEqual(vals, wantVals) {
		t.Fatalf("DecodeCustomParamValues got (%+v, %v), want (%+v, nil)", vals, err, wantVals)
	}
}
