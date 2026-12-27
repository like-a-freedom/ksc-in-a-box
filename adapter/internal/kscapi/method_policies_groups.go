package kscapi

func groupsMethodPoliciesRemainder() map[string]methodPolicy {
	return map[string]methodPolicy{
		MethodGroupIdSuper:                  {},
		MethodGetGroupInfo:                  {},
		MethodGetSubgroups:                  {allowNull: true},
		MethodGetGroupId:                    {},
		MethodMoveHostsFromGroupToGroup:     {replayUnsafe: true, ackOnly: true},
		MethodResolveAndMoveToGroup:         {replayUnsafe: true, ackOnly: true},
		MethodGetDomains:                    {},
		MethodGetDomainHosts:                {},
		MethodAddDomain:                     {replayUnsafe: true, ackOnly: true},
		MethodDelDomain:                     {replayUnsafe: true, ackOnly: true},
		MethodRestartNetworkScanning:        {replayUnsafe: true, ackOnly: true},
		MethodAddHost:                       {replayUnsafe: true},
		MethodUpdateHostsMultiple:           {replayUnsafe: true, ackOnly: true},
		MethodRemoveHost:                    {replayUnsafe: true, ackOnly: true},
		MethodFindHostsAsync:                {replayUnsafe: true, rawDecode: true},
		MethodFindHostsAsyncCancel:          {replayUnsafe: true, ackOnly: true},
		MethodFindHostsAsyncGetAccessor:     {replayUnsafe: true, rawDecode: true},
		MethodZeroVirusCountForGroup:        {replayUnsafe: true, rawDecode: true},
		MethodZeroVirusCountForHosts:        {replayUnsafe: true, rawDecode: true},
		MethodAddHostsForSync:               {replayUnsafe: true, ackOnly: true},
		MethodAddGroupHostsForSync:          {replayUnsafe: true, ackOnly: true},
		MethodGetHostProducts:               {},
		MethodHostGroupSSRead:               {replayUnsafe: true},
		MethodHostGroupSSWrite:              {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSCreateSection:      {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSDeleteSection:      {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSGetNames:           {replayUnsafe: true},
		MethodGetRunTimeInfo:                {},
		MethodGetStaticInfo:                 {},
		MethodSetNextMode:                   {replayUnsafe: true, ackOnly: true},
		MethodGetHostfixesForProductOnHost:  {},
		MethodGetAllHostfixes:               {},
		MethodFindUsers:                     {replayUnsafe: true, rawDecode: true},
		MethodSetLocInfo:                    {replayUnsafe: true, ackOnly: true},
		MethodGetHostTasks:                  {},
		MethodGetComponentsForProductOnHost: {},
		MethodGetInstanceStatistics:         {},
		MethodHWInvAddObject:                {replayUnsafe: true},
		MethodHWInvSetObject:                {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelObject:                {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetWriteOffFlag:          {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetProcessingRules:       {replayUnsafe: true, ackOnly: true},
		MethodHWInvImport:                   {replayUnsafe: true},
		MethodHWInvImportCancel:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelObject2:               {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetCorpFlag2:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetWriteOffFlag2:         {replayUnsafe: true, ackOnly: true},
		MethodHWInvAddDynColumn:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelDynColumn:             {replayUnsafe: true, ackOnly: true},
		MethodInvSetObservedApps:            {replayUnsafe: true, ackOnly: true},
		MethodInvDeleteUninstalledApps:      {replayUnsafe: true, ackOnly: true},
		MethodExportHWInvStorage2:           {replayUnsafe: true},
		MethodExportHWInvStorageCancel:      {replayUnsafe: true, ackOnly: true},
		MethodAdHostsGetChildComputer:       {},
	}
}

// groupsMethodPolicies returns transport allowlist policies for all tags/network-rules/inventory methods verified against KSC Linux 17.0.0.3992.
func groupsMethodPolicies() map[string]methodPolicy {
	m := map[string]methodPolicy{
		// Tags: HostTagsApi, HostTagsRulesApi, CustomParams.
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

		// Network rules: HostMoveRules, ScanDiapasons, NlaDefinedNetworks, SubnetMasks, AdHosts.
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
		MethodSubnetCreate:             {replayUnsafe: true},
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

		// Inventory: HWInvStorage, InventoryApi, DpeKeyService.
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

	// Tags: Instance-qualified ListTags paths (18 paths across 3 instances).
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
