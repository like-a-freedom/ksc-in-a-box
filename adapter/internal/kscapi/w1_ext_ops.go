package kscapi

import "context"

// --- W1.4a: HostTagsApi, ListTags, HostTagsRulesApi, CustomParams ---

// GetHostTags reads tags for a verified existing host GUID.
// Callers MUST verify host existence via GetHostInfo/FindHosts first;
// live KSC Linux 17.0.0.3992 returns KLSTD 1198 assertion failure on unknown GUIDs.
func (c *Client) GetHostTags(ctx context.Context, budget *Budget, hostID string) ([]HostTag, error) {
	req, err := BuildGetHostTagsRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []HostTag
	err = c.CallEnvelope(ctx, budget, MethodGetHostTags, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

// GetHostsTags reads tags for verified existing host GUIDs.
// CRITICAL: Callers MUST verify every host ID exists before calling this method;
// live KSC Linux 17.0.0.3992 crashes kladminserver_srv on a nonexistent GUID.
func (c *Client) GetHostsTags(ctx context.Context, budget *Budget, hostIDs []string) ([]HostTagEntry, error) {
	if len(hostIDs) == 0 {
		return []HostTagEntry{}, nil
	}
	req, err := BuildGetHostsTagsRequest(hostIDs)
	if err != nil {
		return nil, err
	}
	var out []HostTagEntry
	err = c.CallEnvelope(ctx, budget, MethodGetHostsTags, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostsTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListAllTags(ctx context.Context, budget *Budget, listID ListTagID, includeVS *bool) ([]string, error) {
	path, err := listID.GetAllTagsPath()
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, path, BuildListGetAllTagsRequest(includeVS), func(env Envelope) error {
		var derr error
		out, derr = DecodeListAllTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListAddTag(ctx context.Context, budget *Budget, listID ListTagID, tag string) error {
	path, err := listID.AddTagPath()
	if err != nil {
		return err
	}
	req, err := BuildListAddTagRequest(tag)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListRenameTag(ctx context.Context, budget *Budget, listID ListTagID, oldTag, newTag string) error {
	path, err := listID.RenameTagPath()
	if err != nil {
		return err
	}
	req, err := BuildListRenameTagRequest(oldTag, newTag)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListDeleteTags(ctx context.Context, budget *Budget, listID ListTagID, tags []string) error {
	path, err := listID.DeleteTags2Path()
	if err != nil {
		return err
	}
	req, err := BuildListDeleteTags2Request(tags)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListGetTags(ctx context.Context, budget *Budget, listID ListTagID, stringIDs []string, intIDs []int) ([]ListItemTags, error) {
	path, err := listID.GetTagsPath()
	if err != nil {
		return nil, err
	}
	var req map[string]any
	if listID == ListTagHosts {
		if len(intIDs) != 0 {
			return nil, ErrMalformedResponse
		}
		req, err = BuildListGetTagsStringRequest(stringIDs)
	} else {
		if len(stringIDs) != 0 {
			return nil, ErrMalformedResponse
		}
		req, err = BuildListGetTagsIntRequest(intIDs)
	}
	if err != nil {
		return nil, err
	}
	var out []ListItemTags
	err = c.CallEnvelope(ctx, budget, path, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeListTags(listID, env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListSetTags(ctx context.Context, budget *Budget, listID ListTagID, items []ListItemTagMutation, fullReplace bool) error {
	path, err := listID.SetTagsPath()
	if err != nil {
		return err
	}
	req, err := BuildListSetTagsRequest(listID, items, fullReplace)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListTagRules(ctx context.Context, budget *Budget, fields []string) ([]HostTagRule, error) {
	var out []HostTagRule
	err := c.CallEnvelope(ctx, budget, MethodTagRuleList, BuildTagRuleListRequest(fields), func(env Envelope) error {
		var derr error
		out, derr = DecodeHostTagRules(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetTagRule(ctx context.Context, budget *Budget, tagValue string) (HostTagRule, bool, error) {
	req, err := BuildTagRuleGetRequest(tagValue)
	if err != nil {
		return HostTagRule{}, false, err
	}
	var out HostTagRule
	var found bool
	err = c.CallEnvelope(ctx, budget, MethodTagRuleGet, req, func(env Envelope) error {
		var derr error
		out, found, derr = DecodeHostTagRule(env.PxgRetVal)
		return derr
	})
	return out, found, err
}

func (c *Client) UpdateTagRule(ctx context.Context, budget *Budget, in HostTagRuleInput) error {
	req, err := BuildTagRuleUpdateRequest(in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleUpdate, req)
}

func (c *Client) DeleteTagRule(ctx context.Context, budget *Budget, tagValue string) error {
	req, err := BuildTagRuleDeleteRequest(tagValue)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleDelete, req)
}

func (c *Client) ExecuteTagRule(ctx context.Context, budget *Budget, tagValue string) (string, error) {
	req, err := BuildTagRuleExecuteRequest(tagValue)
	if err != nil {
		return "", err
	}
	var guid string
	err = c.CallRaw(ctx, budget, MethodTagRuleExecute, req, func(body []byte) error {
		var derr error
		guid, derr = DecodeExecuteRuleActionGUID(body)
		return derr
	})
	return guid, err
}

func (c *Client) GetCustomParamsSettings(ctx context.Context, budget *Budget, osType CustomParamOSType) (CustomParamsConfig, error) {
	req, err := BuildCustomParamsGetSettingsRequest(osType)
	if err != nil {
		return CustomParamsConfig{}, err
	}
	var out CustomParamsConfig
	err = c.CallRaw(ctx, budget, MethodCustomParamsGetSettings, req, func(body []byte) error {
		var derr error
		out, derr = DecodeCustomParamsSettingsAndParams(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCustomParamValues(ctx context.Context, budget *Budget, deviceID int) ([]CustomParamValue, error) {
	req, err := BuildCustomParamsGetValuesRequest(deviceID)
	if err != nil {
		return nil, err
	}
	var out []CustomParamValue
	err = c.CallEnvelope(ctx, budget, MethodCustomParamsGetValues, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeCustomParamValues(env.PxgRetVal)
		return derr
	})
	return out, err
}

// --- W1.4b: HostMoveRules, ScanDiapasons, NlaDefinedNetworks, SubnetMasks, AdHosts ---

func (c *Client) ListHostMoveRules(ctx context.Context, budget *Budget, fields []string) ([]HostMoveRule, error) {
	if len(fields) == 0 {
		fields = DefaultHostMoveRuleFields
	}
	req, err := BuildHostMoveGetRulesRequest(fields)
	if err != nil {
		return nil, err
	}
	var out []HostMoveRule
	err = c.CallEnvelope(ctx, budget, MethodHostMoveGetRules, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostMoveRules(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostMoveRule(ctx context.Context, budget *Budget, ruleID int) (HostMoveRule, error) {
	req, err := BuildHostMoveGetRuleRequest(ruleID)
	if err != nil {
		return HostMoveRule{}, err
	}
	var out HostMoveRule
	err = c.CallEnvelope(ctx, budget, MethodHostMoveGetRule, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostMoveRule(env)
		return derr
	})
	return out, err
}

func (c *Client) AddHostMoveRule(ctx context.Context, budget *Budget, in HostMoveRuleInput) (int, error) {
	req, err := BuildHostMoveAddRuleRequest(in)
	if err != nil {
		return 0, err
	}
	var id int
	err = c.CallEnvelope(ctx, budget, MethodHostMoveAddRule, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeIntRetVal(env)
		return derr
	})
	return id, err
}

func (c *Client) DeleteHostMoveRule(ctx context.Context, budget *Budget, ruleID int) error {
	req, err := BuildHostMoveDeleteRuleRequest(ruleID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveDeleteRule, req)
}

func (c *Client) ExecuteHostMoveRulesNow(ctx context.Context, budget *Budget, groupID int, ruleIDs []int, options int) (string, error) {
	req, err := BuildHostMoveExecuteRulesNowRequest(groupID, ruleIDs, options)
	if err != nil {
		return "", err
	}
	var guid string
	err = c.CallEnvelope(ctx, budget, MethodHostMoveExecuteRulesNow, req, func(env Envelope) error {
		var derr error
		guid, derr = DecodeActionGUID(env)
		return derr
	})
	return guid, err
}

func (c *Client) GetScanDiapason(ctx context.Context, budget *Budget, id int, fields []string) (ScanDiapason, error) {
	if len(fields) == 0 {
		fields = DefaultDiapasonFields
	}
	req, err := BuildScanGetDiapasonRequest(id, fields)
	if err != nil {
		return ScanDiapason{}, err
	}
	var out ScanDiapason
	err = c.CallEnvelope(ctx, budget, MethodScanGetDiapason, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeScanDiapason(env)
		return derr
	})
	return out, err
}

func (c *Client) AddScanDiapason(ctx context.Context, budget *Budget, in ScanDiapasonInput) (ScanDiapasonWriteResult, error) {
	req, err := BuildScanAddDiapasonRequest(in)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	var out ScanDiapasonWriteResult
	err = c.CallRaw(ctx, budget, MethodScanAddDiapason, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAddDiapasonResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) RemoveScanDiapason(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildScanRemoveDiapasonRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodScanRemoveDiapason, req)
}

func (c *Client) ListNlaNetworks(ctx context.Context, budget *Budget) ([]NlaNetwork, error) {
	var out []NlaNetwork
	err := c.CallRaw(ctx, budget, MethodNlaGetNetworksList, BuildNlaGetNetworksListRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeNlaNetworksList(body)
		return derr
	})
	return out, err
}

func (c *Client) GetNlaNetwork(ctx context.Context, budget *Budget, networkID int) (*NlaNetwork, bool, error) {
	req, err := BuildNlaGetNetworkInfoRequest(networkID)
	if err != nil {
		return nil, false, err
	}
	var out *NlaNetwork
	var found bool
	err = c.CallRaw(ctx, budget, MethodNlaGetNetworkInfo, req, func(body []byte) error {
		var derr error
		out, found, derr = DecodeNlaNetworkInfo(body)
		return derr
	})
	return out, found, err
}

func (c *Client) DeleteNlaNetwork(ctx context.Context, budget *Budget, networkID int) error {
	req, err := BuildNlaDeleteNetworkRequest(networkID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodNlaDeleteNetwork, req)
}

func (c *Client) GetAdOU(ctx context.Context, budget *Budget, idOU int, fields []string) (AdOU, error) {
	req, err := BuildAdHostsGetOURequest(idOU, fields)
	if err != nil {
		return AdOU{}, err
	}
	var out AdOU
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetOU, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdOU(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAdChildComputer(ctx context.Context, budget *Budget, idAdHost int, fields []string) (AdComputer, error) {
	req, err := BuildAdHostsGetChildComputerRequest(idAdHost, fields)
	if err != nil {
		return AdComputer{}, err
	}
	var out AdComputer
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetChildComputer, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdComputer(env)
		return derr
	})
	return out, err
}

// --- W1.4c: HWInvStorage, InventoryApi, DpeKeyService ---

func (c *Client) GetHWInvObject(ctx context.Context, budget *Budget, objID int) (HWInvObject, error) {
	req, err := BuildGetHWInvObjectRequest(objID)
	if err != nil {
		return HWInvObject{}, err
	}
	var out HWInvObject
	err = c.CallRaw(ctx, budget, MethodGetHWInvObject, req, func(body []byte) error {
		var derr error
		out, derr = DecodeGetHWInvObjectResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) GetHWInvProcessingRules(ctx context.Context, budget *Budget) (HWInvProcessingRules, error) {
	var out HWInvProcessingRules
	err := c.CallRaw(ctx, budget, MethodGetProcessingRules, BuildGetProcessingRulesRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeGetProcessingRulesResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) EnumHWInvDynColumns(ctx context.Context, budget *Budget) ([]HWInvDynColumn, error) {
	var out []HWInvDynColumn
	err := c.CallRaw(ctx, budget, MethodEnumDynColumns, BuildEnumDynColumnsRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeEnumDynColumnsResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ListInvProducts(ctx context.Context, budget *Budget) ([]InvProduct, error) {
	var out []InvProduct
	err := c.CallEnvelope(ctx, budget, MethodGetInvProductsList, BuildGetInvProductsListRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvProductsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListInvPatches(ctx context.Context, budget *Budget) ([]InvPatch, error) {
	var out []InvPatch
	err := c.CallEnvelope(ctx, budget, MethodGetInvPatchesList, BuildGetInvPatchesListRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvPatchesEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListObservedApps(ctx context.Context, budget *Budget) ([]string, error) {
	var out []string
	err := c.CallEnvelope(ctx, budget, MethodGetObservedApps, BuildGetObservedAppsRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeObservedAppsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListCompetitorIniFiles(ctx context.Context, budget *Budget, filter CompetitorIniFilter) ([]CompetitorIniFileInfo, error) {
	req, err := BuildGetSrvCompetitorIniFileInfoListRequest(filter)
	if err != nil {
		return nil, err
	}
	var out []CompetitorIniFileInfo
	err = c.CallEnvelope(ctx, budget, MethodGetSrvCompetitorIniFileInfoList, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeSrvCompetitorIniFileInfoListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostInvProducts(ctx context.Context, budget *Budget, hostID string) ([]InvProduct, error) {
	req, err := BuildGetHostInvProductsRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []InvProduct
	err = c.CallEnvelope(ctx, budget, MethodGetHostInvProducts, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInvProductsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostInvPatches(ctx context.Context, budget *Budget, hostID string) ([]InvPatch, error) {
	req, err := BuildGetHostInvPatchesRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []InvPatch
	err = c.CallEnvelope(ctx, budget, MethodGetHostInvPatches, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInvPatchesEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDeviceKeys3(ctx context.Context, budget *Budget, deviceID string) ([]FDEHostDeviceKey, error) {
	req, err := BuildGetDeviceKeys3Request(deviceID)
	if err != nil {
		return nil, err
	}
	var out []FDEHostDeviceKey
	err = c.CallRaw(ctx, budget, MethodGetDeviceKeys3, req, func(body []byte) error {
		var derr error
		out, derr = DecodeGetDeviceKeys3Response(body)
		return derr
	})
	return out, err
}

func (c *Client) GetDevicesInfoForRemovedHosts(ctx context.Context, budget *Budget) ([]FDERemovedHostDevice, error) {
	var out []FDERemovedHostDevice
	err := c.CallRaw(ctx, budget, MethodGetDevicesInfoForRemovedHosts, BuildGetDevicesInfoForRemovedHostsRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeGetDevicesInfoForRemovedHostsResponse(body)
		return derr
	})
	return out, err
}
