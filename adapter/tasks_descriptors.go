package kscapiadapter

// W2 (Tasks), W3 (Policies), and W4 (Events/Incidents/Reports) Operation IDs.
const (
	// W2 Tasks
	OpGetTask      Operation = "tasks.get"
	OpGetTaskStats Operation = "tasks.stats.get"
	OpRunTask      Operation = "tasks.run"
	OpSuspendTask  Operation = "tasks.suspend"
	OpResumeTask   Operation = "tasks.resume"
	OpCancelTask   Operation = "tasks.cancel"
	OpDeleteTask   Operation = "tasks.delete"
	OpGetTaskGroup Operation = "tasks.group.get"
	OpExportTask   Operation = "tasks.export"

	// W3 Policies
	OpListGroupPolicies          Operation = "policies.group.list"
	OpListEffectiveGroupPolicies Operation = "policies.group.effective.list"
	OpGetPolicy                  Operation = "policies.get"
	OpDeletePolicy               Operation = "policies.delete"
	OpSetPolicyActive            Operation = "policies.active.set"
	OpMakePolicyRoaming          Operation = "policies.roaming.set"
	OpGetOutbreakPolicies        Operation = "policies.outbreak.get"
	OpListPolicyProfiles         Operation = "policies.profiles.list"
	OpDeletePolicyProfile        Operation = "policies.profiles.delete"

	// W4 Events, Incidents, Queries & Reports
	OpGetNotificationSettings Operation = "events.notifications.settings.get"
	OpGetNotificationLimits   Operation = "events.notifications.limits.get"
	OpGetSiemSettings         Operation = "events.siem.settings.get"
	OpGetSmsSendersAllowed    Operation = "events.sms.allowed.get"
	OpGetSpamList             Operation = "events.spam.list"
	OpDeleteIncident          Operation = "incidents.delete"
	OpGetQuery                Operation = "queries.get"
	OpDeleteQuery             Operation = "queries.delete"
	OpListReportTypes         Operation = "reports.types.list"
	OpListReports             Operation = "reports.list"
	OpGetReport               Operation = "reports.get"
	OpDeleteReport            Operation = "reports.delete"
	OpListDashboards          Operation = "reports.dashboards.list"
)

// TasksEventsPolicyDescriptors returns OperationDescriptors for Tasks,
// Policies, and Events/Incidents/Reports.
func TasksEventsPolicyDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		// W2 Tasks
		readDesc(OpGetTask, "getTask", "Tasks.GetTask"),
		readDesc(OpGetTaskStats, "getTaskStats", "Tasks.GetTaskStatistics"),
		withPrecondition(execDesc(OpRunTask, "runTask", DurationKSCTask, "Tasks.RunTask"), PreconditionFingerprint),
		withPrecondition(execDesc(OpSuspendTask, "suspendTask", DurationBounded, "Tasks.SuspendTask"), PreconditionFingerprint),
		withPrecondition(execDesc(OpResumeTask, "resumeTask", DurationBounded, "Tasks.ResumeTask"), PreconditionFingerprint),
		withPrecondition(execDesc(OpCancelTask, "cancelTask", DurationBounded, "Tasks.CancelTask"), PreconditionFingerprint),
		withPrecondition(deleteDesc(OpDeleteTask, "deleteTask", EvidenceDocumented, "Tasks.DeleteTask"), PreconditionFingerprint),
		readDesc(OpGetTaskGroup, "getTaskGroup", "Tasks.GetTaskGroup"),
		readDesc(OpExportTask, "exportTask", "GroupTaskControlApi.ExportTask"),

		// W3 Policies
		readDesc(OpListGroupPolicies, "listGroupPolicies", "Policy.GetPoliciesForGroup"),
		readDesc(OpListEffectiveGroupPolicies, "listEffectiveGroupPolicies", "Policy.GetEffectivePoliciesForGroup"),
		readDesc(OpGetPolicy, "getPolicy", "Policy.GetPolicyData"),
		withPrecondition(deleteDesc(OpDeletePolicy, "deletePolicy", EvidenceDocumented, "Policy.DeletePolicy"), PreconditionFingerprint),
		withPrecondition(updateDesc(OpSetPolicyActive, "setPolicyActive", BlastRadiusGroupSubtree, "Policy.MakePolicyActive"), PreconditionFingerprint),
		withPrecondition(updateDesc(OpMakePolicyRoaming, "makePolicyRoaming", BlastRadiusGroupSubtree, "Policy.MakePolicyRoaming"), PreconditionFingerprint),
		readDesc(OpGetOutbreakPolicies, "getOutbreakPolicies", "Policy.GetOutbreakPolicies"),
		readDesc(OpListPolicyProfiles, "listPolicyProfiles", "PolicyProfiles.EnumProfiles"),
		withPrecondition(deleteDesc(OpDeletePolicyProfile, "deletePolicyProfile", EvidenceDocumented, "PolicyProfiles.DeleteProfile"), PreconditionFingerprint),

		// W4 Events, Incidents, Queries, Reports
		readDesc(OpGetNotificationSettings, "getNotificationSettings", "EventNotificationProperties.GetDefaultSettings"),
		readDesc(OpGetNotificationLimits, "getNotificationLimits", "EventNotificationProperties.GetNotificationLimits"),
		readDesc(OpGetSiemSettings, "getSiemSettings", "SiemExport.GetSiemSettings"),
		readDesc(OpGetSmsSendersAllowed, "getSmsSendersAllowed", "SmsSenders.HasAllowedSenders"),
		readDesc(OpGetSpamList, "getSpamList", "SpamEvents.GetSpamList"),
		deleteDesc(OpDeleteIncident, "deleteIncident", EvidenceDocumented, "HostGroup.DeleteIncident"),
		readDesc(OpGetQuery, "getQuery", "QueriesStorage.GetQuery"),
		withPrecondition(deleteDesc(OpDeleteQuery, "deleteQuery", EvidenceDocumented, "QueriesStorage.DeleteQuery"), PreconditionFingerprint),
		readDesc(OpListReportTypes, "listReportTypes", "ReportManager.EnumReportTypes"),
		readDesc(OpListReports, "listReports", "ReportManager.EnumReports"),
		readDesc(OpGetReport, "getReport", "ReportManager.GetReportInfo"),
		withPrecondition(deleteDesc(OpDeleteReport, "deleteReport", EvidenceDocumented, "ReportManager.RemoveReport"), PreconditionFingerprint),
		readDesc(OpListDashboards, "listDashboards", "ReportManager.GetAvailableDashboards"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}

// W2 closure canonical dotted Operation IDs.
const (
	OpRequestTaskStatistics   Operation = "tasks.statistics.request"
	OpGetTaskByRevision       Operation = "tasks.revision.get"
	OpRestoreTaskFromRevision Operation = "tasks.revision.restore"
	OpImportTask              Operation = "tasks.import"
	OpCommitImportedTask      Operation = "tasks.import.commit"
	OpGetHostTaskData         Operation = "host_tasks.data.get"
	OpCreateHostTask          Operation = "host_tasks.create"
	OpUpdateHostTask          Operation = "host_tasks.update"
	OpDeleteHostTask          Operation = "host_tasks.delete"
	OpSetHostTaskStartEvent   Operation = "host_tasks.start_event.set"
	OpGetHostTaskStartEvent   Operation = "host_tasks.start_event.get"
	OpGetTaskStats2           Operation = "tasks.stats2.get"
	OpGetTaskHistory          Operation = "tasks.history.get"
	OpGetTaskData             Operation = "tasks.data.get"
	OpCreateTask              Operation = "tasks.create"
	OpUpdateTask              Operation = "tasks.update"
	OpAddHostToTask           Operation = "tasks.hosts.add"
	OpSetTaskStartEvent       Operation = "tasks.start_event.set"
	OpGetTaskStartEvent       Operation = "tasks.start_event.get"
	OpListDeviceTasks         Operation = "devices.tasks.list"
	OpResolveTaskID           Operation = "tasks.resolve"
	OpUpdateCredPasswords     Operation = "tasks.credentials.update"
	OpCancelCredUpdate        Operation = "tasks.credentials.cancel"
)

// TaskClosureDescriptors returns descriptors for W2 closure methods.
func TaskClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		execDesc(OpRequestTaskStatistics, "requestTaskStatistics", DurationBounded, "GroupTaskControlApi.RequestStatistics"),
		readDesc(OpGetTaskByRevision, "getTaskByRevision", "GroupTaskControlApi.GetTaskByRevision"),
		withPrecondition(updateDesc(OpRestoreTaskFromRevision, "restoreTaskFromRevision", BlastRadiusTarget, "GroupTaskControlApi.RestoreTaskFromRevision"), PreconditionFingerprint),
		updateDesc(OpImportTask, "importTask", BlastRadiusTarget, "GroupTaskControlApi.ImportTask"),
		updateDesc(OpCommitImportedTask, "commitImportedTask", BlastRadiusTarget, "GroupTaskControlApi.CommitImportedTask"),
		readDesc(OpGetHostTaskData, "getHostTaskData", "HostTasks.GetTaskData"),
		updateDesc(OpCreateHostTask, "createHostTask", BlastRadiusTarget, "HostTasks.AddTask"),
		withPrecondition(updateDesc(OpUpdateHostTask, "updateHostTask", BlastRadiusTarget, "HostTasks.UpdateTask"), PreconditionFingerprint),
		deleteDesc(OpDeleteHostTask, "deleteHostTask", EvidenceDocumented, "HostTasks.DeleteTask"),
		updateDesc(OpSetHostTaskStartEvent, "setHostTaskStartEvent", BlastRadiusTarget, "HostTasks.SetTaskStartEvent"),
		readDesc(OpGetHostTaskStartEvent, "getHostTaskStartEvent", "HostTasks.GetTaskStartEvent"),
		readDesc(OpGetTaskStats2, "getTaskStats2", "Tasks.GetTaskStatistics2"),
		readDesc(OpGetTaskHistory, "getTaskHistory", "Tasks.GetTaskHistory"),
		readDesc(OpGetTaskData, "getTaskData", "Tasks.GetTaskData"),
		updateDesc(OpCreateTask, "createTask", BlastRadiusTarget, "Tasks.AddTask"),
		withPrecondition(updateDesc(OpUpdateTask, "updateTask", BlastRadiusTarget, "Tasks.UpdateTask"), PreconditionFingerprint),
		updateDesc(OpAddHostToTask, "addHostToTask", BlastRadiusTarget, "Tasks.AddHostToTask"),
		updateDesc(OpSetTaskStartEvent, "setTaskStartEvent", BlastRadiusTarget, "Tasks.SetTaskStartEvent"),
		readDesc(OpGetTaskStartEvent, "getTaskStartEvent", "Tasks.GetTaskStartEvent"),
		readDesc(OpListDeviceTasks, "listDeviceTasks", "Tasks.GetAllTasksOfHost"),
		readDesc(OpResolveTaskID, "resolveTaskId", "Tasks.ResolveTaskId"),
		execDesc(OpUpdateCredPasswords, "updateTaskCredPasswords", DurationBounded, "Tasks.UpdateCredPasswords"),
		execDesc(OpCancelCredUpdate, "cancelTaskCredUpdate", DurationBounded, "Tasks.CancelUpdateCredPasswords"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
