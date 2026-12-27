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

func execDesc(id Operation, openAPIID string, duration DurationKind, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactExecute,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusTarget,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           duration,
		Secrets:            SecretsNone,
		Evidence:           EvidenceDocumented,
		NativeMethods:      methods,
	}
}

func updateDesc(id Operation, openAPIID string, radius BlastRadius, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactUpdate,
		Replay:             ReplayUnknown,
		BlastRadius:        radius,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceDocumented,
		NativeMethods:      methods,
	}
}

func withPrecondition(d OperationDescriptor, mode PreconditionMode) OperationDescriptor {
	d.Precondition = mode
	return d
}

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
