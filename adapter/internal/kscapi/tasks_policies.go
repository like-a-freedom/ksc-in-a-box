package kscapi

// taskMethodPolicies returns the complete transport allowlist definitions
// for all 45 W2 Tasks methods, ready for registerMethodPolicies() in registry.go.
func taskMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// GroupTaskControlApi (7).
		MethodGroupTaskResetClusterIterator: {replayUnsafe: true},
		MethodGroupTaskRequestStatistics:    {replayUnsafe: true, ackOnly: true},
		MethodGroupTaskGetByRevision:        {},
		MethodGroupTaskRestoreFromRevision:  {replayUnsafe: true, ackOnly: true},
		MethodGroupTaskExport:               {},
		MethodGroupTaskImport:               {replayUnsafe: true, rawDecode: true},
		MethodGroupTaskCommitImport:         {replayUnsafe: true},

		// HostTasks (8).
		MethodHostTasksResetIterator: {replayUnsafe: true, ackOnly: true},
		MethodHostTasksGetNext:       {replayUnsafe: true, rawDecode: true, allowNull: true},
		MethodHostTasksGetData:       {},
		MethodHostTasksAdd:           {replayUnsafe: true},
		MethodHostTasksUpdate:        {replayUnsafe: true, ackOnly: true},
		MethodHostTasksDelete:        {replayUnsafe: true, ackOnly: true},
		MethodHostTasksSetStartEvent: {replayUnsafe: true, ackOnly: true},
		MethodHostTasksGetStartEvent: {},

		// Tasks (30).
		MethodTasksGet:                     {},
		MethodTasksRun:                     {replayUnsafe: true, ackOnly: true},
		MethodTasksSuspend:                 {replayUnsafe: true, ackOnly: true},
		MethodTasksResume:                  {replayUnsafe: true, ackOnly: true},
		MethodTasksCancel:                  {replayUnsafe: true, ackOnly: true},
		MethodTasksGetStatistics:           {},
		MethodTasksGetStatistics2:          {},
		MethodTasksGetHistory:              {replayUnsafe: true, rawDecode: true},
		MethodTasksDelete:                  {replayUnsafe: true, ackOnly: true},
		MethodTasksGetData:                 {},
		MethodTasksAdd:                     {replayUnsafe: true},
		MethodTasksUpdate:                  {replayUnsafe: true, ackOnly: true},
		MethodTasksAddHost:                 {replayUnsafe: true, ackOnly: true},
		MethodTasksProtectPassword:         {replayUnsafe: true},
		MethodTasksSetStartEvent:           {replayUnsafe: true, ackOnly: true},
		MethodTasksGetStartEvent:           {},
		MethodTasksResetHostStatusIterator: {replayUnsafe: true, rawDecode: true},
		MethodTasksGetNextHostStatus:       {replayUnsafe: true, rawDecode: true},
		MethodTasksResetHostStatusIterEx:   {replayUnsafe: true, rawDecode: true},
		MethodTasksGetHostStatusCount:      {},
		MethodTasksGetHostStatusRange:      {rawDecode: true, allowNull: true},
		MethodTasksReleaseHostStatusIter:   {replayUnsafe: true, ackOnly: true},
		MethodTasksGetAllOfHost:            {},
		MethodTasksGetGroup:                {},
		MethodTasksResolveID:               {},
		MethodTasksResetIterator:           {replayUnsafe: true, rawDecode: true},
		MethodTasksGetNext:                 {replayUnsafe: true, rawDecode: true, allowNull: true},
		MethodTasksReleaseIterator:         {replayUnsafe: true, ackOnly: true},
		MethodTasksUpdateCredPasswords:     {replayUnsafe: true},
		MethodTasksCancelUpdateCredPwds:    {replayUnsafe: true, ackOnly: true},
	}
}

// IsTaskNotFound reports whether err represents a missing task or group task
// (KLSTD 1186 or KLTSK 3702).
