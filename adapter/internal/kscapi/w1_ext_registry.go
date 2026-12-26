package kscapi

// w1ExtMethodPolicies returns transport allowlist policies for all W1.4a, W1.4b,
// and W1.4c methods verified against KSC Linux 17.0.0.3992.
func w1ExtMethodPolicies() map[string]methodPolicy {
	m := map[string]methodPolicy{
		// W1.4a: HostTagsApi, HostTagsRulesApi, CustomParams.
		// Safety note: callers MUST verify host existence before calling
		// MethodGetHostTags or MethodGetHostsTags (live server crash on unknown GUID).
		MethodGetHostTags:             {},
		MethodGetHostsTags:            {},
		MethodTagRuleGet:              {allowNull: true},
		MethodTagRuleList:             {allowNull: true},
		MethodTagRuleUpdate:           {replayUnsafe: true, ackOnly: true},
		MethodTagRuleDelete:           {replayUnsafe: true, ackOnly: true},
		MethodTagRuleExecute:          {replayUnsafe: true, rawDecode: true},
		MethodTagRuleCancelAction:     {replayUnsafe: true, ackOnly: true},
		MethodCustomParamsGetSettings: {rawDecode: true},
		MethodCustomParamsGetValues:   {},
		MethodCustomParamsSetSettings: {replayUnsafe: true, ackOnly: true},
		MethodCustomParamsSetValues:   {replayUnsafe: true, ackOnly: true},

		// W1.4b: HostMoveRules, ScanDiapasons, NlaDefinedNetworks, SubnetMasks, AdHosts.
		MethodHostMoveGetRule:          {},
		MethodHostMoveGetRules:         {allowNull: true},
		MethodHostMoveAddRule:          {replayUnsafe: true},
		MethodHostMoveUpdateRule:       {replayUnsafe: true, ackOnly: true},
		MethodHostMoveUpdateRules:      {replayUnsafe: true, ackOnly: true},
		MethodHostMoveDeleteRule:       {replayUnsafe: true, ackOnly: true},
		MethodHostMoveSetRulesOrder:    {replayUnsafe: true, ackOnly: true},
		MethodHostMoveExecuteRulesNow:  {replayUnsafe: true, allowNull: true},
		MethodScanGetDiapason:          {},
		MethodScanGetDiapasons:         {replayUnsafe: true},
		MethodScanAddDiapason:          {replayUnsafe: true, rawDecode: true},
		MethodScanUpdateDiapason:       {replayUnsafe: true, rawDecode: true},
		MethodScanRemoveDiapason:       {replayUnsafe: true, ackOnly: true},
		MethodScanNotifyDpnsTask:       {replayUnsafe: true, ackOnly: true},
		MethodNlaGetNetworkInfo:        {rawDecode: true},
		MethodNlaGetNetworksList:       {rawDecode: true},
		MethodNlaAddNetwork:            {replayUnsafe: true},
		MethodNlaSetNetworkInfo:        {replayUnsafe: true, ackOnly: true},
		MethodNlaDeleteNetwork:         {replayUnsafe: true, ackOnly: true},
		MethodSubnetCreate:             {replayUnsafe: true, ackOnly: true},
		MethodSubnetModify:             {replayUnsafe: true, allowNull: true},
		MethodSubnetDelete:             {replayUnsafe: true, ackOnly: true},
		MethodAdHostsGetChildComputers: {replayUnsafe: true},
		MethodAdHostsGetChildOUs:       {replayUnsafe: true},
		MethodAdHostsGetOU:             {},
		MethodAdHostsGetChildComputer:  {},
		MethodAdHostsFindAdGroups:      {replayUnsafe: true, rawDecode: true},
		MethodAdHostsUpdateOU:          {replayUnsafe: true, ackOnly: true},
		MethodAdHostsAddOU:             {replayUnsafe: true, ackOnly: true},
		MethodAdHostsRemoveOU:          {replayUnsafe: true, ackOnly: true},

		// W1.4c: HWInvStorage, InventoryApi, DpeKeyService.
		// Note: HWInvStorage.ExportHWInvStorage2 fails asynchronously with KLSTD 1194
		// on Linux 17.0.0.3992; it stays allowlisted only for explicit probe/error
		// handling and must NOT be exposed as working export routes.
		MethodGetHWInvObject:                  {rawDecode: true},
		MethodGetProcessingRules:              {rawDecode: true},
		MethodEnumDynColumns:                  {rawDecode: true},
		MethodExportHWInvStorage2:             {replayUnsafe: true},
		MethodExportHWInvStorageGetData:       {rawDecode: true},
		MethodExportHWInvStorageCancel:        {replayUnsafe: true, ackOnly: true},
		MethodGetInvProductsList:              {},
		MethodGetInvPatchesList:               {},
		MethodGetSrvCompetitorIniFileInfoList: {},
		MethodGetObservedApps:                 {},
		MethodGetHostInvProducts:              {},
		MethodGetHostInvPatches:               {},
		MethodGetDeviceKeys3:                  {rawDecode: true},
		MethodGetDevicesInfoForRemovedHosts:   {rawDecode: true},
	}

	// W1.4a: Instance-qualified ListTags paths (18 paths across 3 instances).
	for _, listID := range []ListTagID{ListTagHosts, ListTagInventory, ListTagUmdmDevice} {
		if p, err := listID.GetAllTagsPath(); err == nil {
			m[p] = methodPolicy{}
		}
		if p, err := listID.GetTagsPath(); err == nil {
			m[p] = methodPolicy{}
		}
		if p, err := listID.AddTagPath(); err == nil {
			m[p] = methodPolicy{replayUnsafe: true, ackOnly: true}
		}
		if p, err := listID.SetTagsPath(); err == nil {
			m[p] = methodPolicy{replayUnsafe: true, ackOnly: true}
		}
		if p, err := listID.DeleteTags2Path(); err == nil {
			m[p] = methodPolicy{replayUnsafe: true, ackOnly: true}
		}
		if p, err := listID.RenameTagPath(); err == nil {
			m[p] = methodPolicy{replayUnsafe: true, ackOnly: true}
		}
	}
	return m
}
