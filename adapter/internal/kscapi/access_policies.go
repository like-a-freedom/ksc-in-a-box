package kscapi

func accessTopologyMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// HstAccessControl (26)
		MethodHstAccessModifyScObjectAcl:        {replayUnsafe: true, ackOnly: true},
		MethodHstAccessModifyScVServerAcl:       {replayUnsafe: true, ackOnly: true},
		MethodHstAccessSetScObjectAcl:           {replayUnsafe: true, ackOnly: true},
		MethodHstAccessSetScVServerAcl:          {replayUnsafe: true, ackOnly: true},
		MethodHstAccessGetScObjectAcl:           {rawDecode: true},
		MethodHstAccessGetScVServerAcl:          {rawDecode: true},
		MethodHstAccessDeleteScObjectAcl:        {replayUnsafe: true, ackOnly: true},
		MethodHstAccessDeleteScVServerAcl:       {replayUnsafe: true, ackOnly: true},
		MethodHstAccessGetVisualView:            {rawDecode: true},
		MethodHstAccessCheckToAdmGroup:          {},
		MethodHstAccessGetAccessibleFuncAreas:   {rawDecode: true},
		MethodHstAccessGetMapFuncAreaToPolicies: {},
		MethodHstAccessGetMapFuncAreaToSettings: {},
		MethodHstAccessGetMapFuncAreaToTasks:    {},
		MethodHstAccessGetMapFuncAreaToReports:  {},
		MethodHstAccessAddRole:                  {replayUnsafe: true},
		MethodHstAccessUpdateRole:               {replayUnsafe: true},
		MethodHstAccessDeleteRole:               {replayUnsafe: true, ackOnly: true},
		MethodHstAccessGetRole:                  {},
		MethodHstAccessFindRoles:                {replayUnsafe: true, rawDecode: true},
		MethodHstAccessGetTrustee:               {},
		MethodHstAccessFindTrustees:             {replayUnsafe: true, rawDecode: true},
		MethodHstAccessGetPolicyReadonlyNodes:   {},
		MethodHstAccessGetSettingsReadonlyNodes: {},
		MethodHstAccessIsTaskTypeReadonly:       {},
		MethodHstAccessCheckEffectiveRights:     {},

		// SecurityPolicy (14)
		MethodSecPolicyAddUser:                     {replayUnsafe: true},
		MethodSecPolicyDeleteUser:                  {replayUnsafe: true, ackOnly: true},
		MethodSecPolicyUpdateUser:                  {replayUnsafe: true, ackOnly: true},
		MethodSecPolicyGetUsers:                    {},
		MethodSecPolicyChangeUserPassword:          {replayUnsafe: true, ackOnly: true},
		MethodSecPolicyGetCurrentUserId:            {rawDecode: true},
		MethodSecPolicyGetCurrentUserTrusteeId:     {},
		MethodSecPolicyGetCurrentUserId2:           {rawDecode: true},
		MethodSecPolicyUpdateTrustee:               {replayUnsafe: true, ackOnly: true},
		MethodSecPolicySavePerUserData:             {replayUnsafe: true, ackOnly: true},
		MethodSecPolicyLoadPerUserData:             {},
		MethodSecPolicySavePerUserData2:            {replayUnsafe: true, ackOnly: true},
		MethodSecPolicyLoadPerUserData2:            {},
		MethodSecPolicyIsCurrentUserPassExpiration: {},

		// SecurityPolicy3 (10)
		MethodSecPolicy3AddSecurityGroup:               {replayUnsafe: true},
		MethodSecPolicy3UpdateSecurityGroup:            {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3DeleteSecurityGroup:            {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3AddUserIntoSecurityGroup:       {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3DeleteUserFromSecurityGroup:    {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3MoveUserIntoOtherSecurityGroup: {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3AddTrusteeIntoSecurityGroup:    {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3DeleteTrusteeFromSecurityGroup: {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3MoveTrusteeIntoOtherSecGroup:   {replayUnsafe: true, ackOnly: true},
		MethodSecPolicy3CloseUserConnections:           {replayUnsafe: true, ackOnly: true},

		// TotpGlobalSettings (5)
		MethodTotpGlobalSet2FaRequiredForAll: {replayUnsafe: true, ackOnly: true},
		MethodTotpGlobalGet2FaRequiredForAll: {},
		MethodTotpGlobalSetSettings:          {replayUnsafe: true, ackOnly: true},
		MethodTotpGlobalGetSettings:          {rawDecode: true},
		MethodTotpGlobalIfCanConfigure2Fa:    {rawDecode: true},

		// TotpUserSettings (7)
		MethodTotpUserClearSecret:              {replayUnsafe: true, ackOnly: true},
		MethodTotpUserIfCanClear2FaSecret:      {rawDecode: true},
		MethodTotpUserAddToTotpRequrementExcep: {replayUnsafe: true, ackOnly: true},
		MethodTotpUserIfEnabled2FaForUser:      {},
		MethodTotpUserCheck2FaForUser:          {replayUnsafe: true},
		MethodTotpUserAddToSetupAllowedList:    {replayUnsafe: true, ackOnly: true},
		MethodTotpUserClearSecret2:             {replayUnsafe: true, ackOnly: true},

		// CgwHelper (3)
		MethodCgwGetSlaveServerLocation:   {},
		MethodCgwGetSlaveServerVsLocation: {},
		MethodCgwGetNagentLocation:        {},

		// GatewayConnection (5)
		MethodGwPrepareConnection:            {replayUnsafe: true, rawDecode: true},
		MethodGwPrepareToSecondaryServer:     {replayUnsafe: true, rawDecode: true},
		MethodGwPrepareTunnelConnection:      {replayUnsafe: true, rawDecode: true},
		MethodGwPrepareHybridToSecondaryPort: {replayUnsafe: true},
		MethodGwCloseHybridToSecondaryPort:   {replayUnsafe: true, ackOnly: true},

		// GroupSync (3)
		MethodGroupSyncGetInfo:         {},
		MethodGroupSyncGetHostsInfo:    {replayUnsafe: true},
		MethodGroupSyncGetDeliveryTime: {},

		// GroupSyncIterator (2)
		MethodGroupSyncIterGetNextItems: {replayUnsafe: true, rawDecode: true},
		MethodGroupSyncIterRelease:      {replayUnsafe: true, ackOnly: true},

		// ServerHierarchy (6)
		MethodSrvHierGetChildServers:  {},
		MethodSrvHierGetServerInfo:    {},
		MethodSrvHierRegisterServer:   {replayUnsafe: true},
		MethodSrvHierDelServer:        {replayUnsafe: true, ackOnly: true},
		MethodSrvHierUpdateServer:     {replayUnsafe: true, ackOnly: true},
		MethodSrvHierFindSlaveServers: {replayUnsafe: true, rawDecode: true},

		// VServers (9)
		MethodVServersGetVServers:        {},
		MethodVServersGetVServerInfo:     {},
		MethodVServersAddVServerInfo:     {replayUnsafe: true},
		MethodVServersUpdateVServerInfo:  {replayUnsafe: true, ackOnly: true},
		MethodVServersDelVServer:         {replayUnsafe: true, rawDecode: true},
		MethodVServersMoveVServer:        {replayUnsafe: true, rawDecode: true},
		MethodVServersSetPermissions:     {replayUnsafe: true, ackOnly: true},
		MethodVServersGetPermissions:     {},
		MethodVServersRecallCertAndClose: {replayUnsafe: true, ackOnly: true},

		// VServers2 (2)
		MethodVServers2GetStatistic:  {},
		MethodVServers2GetStatistic2: {},
	}
}
