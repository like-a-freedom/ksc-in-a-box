package kscapi

// policyMethodPolicies returns the transport allowlist entries for all 49 policy
// Policies and Settings methods (ExtAud 3, Policy 18, PolicyProfiles 12,
// SrvSsRevision 4, SsContents 12).
//
// Handle-scoped reads (Ss_Read, SS_GetNames, SsRevision_GetNames,
// SsRevision_ReadSection) are marked replayUnsafe so session-expiry recovery
// never replays against a stale or cross-session handle.
func policyMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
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

		// SrvSsRevision (4, internal)
		MethodSrvSsRevisionOpen:        {replayUnsafe: true},
		MethodSrvSsRevisionClose:       {replayUnsafe: true, ackOnly: true},
		MethodSrvSsRevisionGetNames:    {replayUnsafe: true},
		MethodSrvSsRevisionReadSection: {replayUnsafe: true},

		// SsContents (12, internal)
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
}
