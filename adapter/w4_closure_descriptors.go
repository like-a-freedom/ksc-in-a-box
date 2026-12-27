package kscapiadapter

import "time"

// W4 closure canonical dotted Operation IDs.
const (
	OpSetNotificationSettings   Operation = "events.notifications.settings.set"
	OpTestNotification          Operation = "events.notifications.test"
	OpSetNotificationLimits     Operation = "events.notifications.limits.set"
	OpCreateEventProcessing     Operation = "events.processing.create"
	OpCreateEventProcessing2    Operation = "events.processing.create2"
	OpCreateEventProcForHost    Operation = "events.processing.create_for_host"
	OpCreateEventProcForHost2   Operation = "events.processing.create_for_host2"
	OpGetKillChain              Operation = "events.killchain.get"
	OpGetKillChain2             Operation = "events.killchain.get2"
	OpSetSiemSettings           Operation = "events.siem.settings.set"
	OpTestSiemSettings          Operation = "events.siem.test"
	OpAllowSmsSenders           Operation = "events.sms.allowed.set"
	OpRemoveSpamEvents          Operation = "events.spam.remove"
	OpAddSpamExclusion          Operation = "events.spam.exclusion.add"
	OpRemoveSpamExclusion       Operation = "events.spam.exclusion.remove"
	OpFindIncidents             Operation = "incidents.find"
	OpCreateIncident            Operation = "incidents.create"
	OpUpdateIncident            Operation = "incidents.update"
	OpListQueryIDs              Operation = "queries.ids.list"
	OpListQueriesByType         Operation = "queries.list_by_type"
	OpCreateQuery               Operation = "queries.create"
	OpUpdateQuery               Operation = "queries.update"
	OpExportQuery               Operation = "queries.export"
	OpImportQuery               Operation = "queries.import"
	OpGetReportTypeInfo         Operation = "reports.types.detailed.get"
	OpGetDefaultReportInfo      Operation = "reports.default_info.get"
	OpCreateReport              Operation = "reports.create"
	OpUpdateReport              Operation = "reports.update"
	OpExecuteReportAsync        Operation = "reports.execute_async"
	OpGetReportAsyncData        Operation = "reports.execute_async.data.get"
	OpCancelReportAsync         Operation = "reports.execute_async.cancel"
	OpCreateReportChartPNG      Operation = "reports.chart.png"
	OpListReportIDs             Operation = "reports.ids.list"
	OpGetReportCommonData       Operation = "reports.common.get"
	OpGetReportConstantOutput   Operation = "reports.constant_output.get"
	OpRequestReportStats        Operation = "reports.statistics.request"
	OpCancelReportStats         Operation = "reports.statistics.cancel"
	OpGetReportStatsData        Operation = "reports.statistics.get"
	OpCollectReportStatsAsync   Operation = "reports.statistics.collect_async"
	OpCollectReportStatsGetData Operation = "reports.statistics.collect_async_get_data"
	OpCancelCollectReportStats  Operation = "reports.statistics.collect_async.cancel"
	OpGetReportFilterSettings   Operation = "reports.filter_settings.get"
	OpCancelReportWaitSlaves    Operation = "reports.execute_async.cancel_waiting"
	OpResetReportStats          Operation = "reports.statistics.reset"
)

// EventClosureDescriptors returns descriptors for W4 closure methods.
func EventClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDesc(OpSetNotificationSettings, "setNotificationSettings", BlastRadiusServer, "EventNotificationProperties.SetDefaultSettings"),
		execDesc(OpTestNotification, "testNotification", DurationBounded, "EventNotificationProperties.TestNotification"),
		updateDesc(OpSetNotificationLimits, "setNotificationLimits", BlastRadiusServer, "EventNotificationProperties.SetNotificationLimits"),
		execDesc(OpCreateEventProcessing, "createEventProcessing", DurationBounded, "EventProcessingFactory.CreateEventProcessing"),
		execDesc(OpCreateEventProcessing2, "createEventProcessing2", DurationBounded, "EventProcessingFactory.CreateEventProcessing2"),
		execDesc(OpCreateEventProcForHost, "createEventProcessingForHost", DurationBounded, "EventProcessingFactory.CreateEventProcessingForHost"),
		execDesc(OpCreateEventProcForHost2, "createEventProcessingForHost2", DurationBounded, "EventProcessingFactory.CreateEventProcessingForHost2"),
		readDesc(OpGetKillChain, "getKillChainByIds", "KillChain.GetByIDs"),
		readDesc(OpGetKillChain2, "getKillChainByIds2", "KillChain.GetByIDs2"),
		updateDesc(OpSetSiemSettings, "setSiemSettings", BlastRadiusServer, "SiemExport.SetSiemSettings"),
		execDesc(OpTestSiemSettings, "testSiemSettings", DurationBounded, "SiemExport.TestSiemSettings"),
		updateDesc(OpAllowSmsSenders, "allowSmsSenders", BlastRadiusServer, "SmsSenders.AllowSenders"),
		deleteDesc(OpRemoveSpamEvents, "removeSpamEvents", EvidenceDocumented, "SpamEvents.RemoveFromSpamList"),
		updateDesc(OpAddSpamExclusion, "addSpamExclusion", BlastRadiusServer, "SpamEvents.AddToExclusion"),
		updateDesc(OpRemoveSpamExclusion, "removeSpamExclusion", BlastRadiusServer, "SpamEvents.RemoveFromExclusion"),
		readDesc(OpFindIncidents, "findIncidents", "HostGroup.FindIncidents"),
		updateDesc(OpCreateIncident, "createIncident", BlastRadiusTarget, "HostGroup.AddIncident"),
		withPrecondition(updateDesc(OpUpdateIncident, "updateIncident", BlastRadiusTarget, "HostGroup.UpdateIncident"), PreconditionFingerprint),
		readDesc(OpListQueryIDs, "listQueryIds", "QueriesStorage.GetQueryIds"),
		readDesc(OpListQueriesByType, "listQueriesByType", "QueriesStorage.GetQueries"),
		updateDesc(OpCreateQuery, "createQuery", BlastRadiusTarget, "QueriesStorage.AddQuery"),
		withPrecondition(updateDesc(OpUpdateQuery, "updateQuery", BlastRadiusTarget, "QueriesStorage.UpdateQuery"), PreconditionFingerprint),
		readDesc(OpExportQuery, "exportQuery", "QueriesStorage.ExportQuery"),
		updateDesc(OpImportQuery, "importQuery", BlastRadiusTarget, "QueriesStorage.ImportQuery"),
		readDesc(OpGetReportTypeInfo, "getReportTypeDetailedInfo", "ReportManager.GetReportTypeDetailedInfo"),
		readDesc(OpGetDefaultReportInfo, "getDefaultReportInfo", "ReportManager.GetDefaultReportInfo"),
		updateDesc(OpCreateReport, "createReport", BlastRadiusTarget, "ReportManager.AddReport"),
		withPrecondition(updateDesc(OpUpdateReport, "updateReport", BlastRadiusTarget, "ReportManager.UpdateReport"), PreconditionFingerprint),
		execDesc(OpExecuteReportAsync, "executeReportAsync", DurationAsyncAction, "ReportManager.ExecuteReportAsync"),
		readDesc(OpGetReportAsyncData, "getReportAsyncData", "ReportManager.ExecuteReportAsyncGetData"),
		execDesc(OpCancelReportAsync, "cancelReportAsync", DurationBounded, "ReportManager.ExecuteReportAsyncCancel"),
		readDesc(OpCreateReportChartPNG, "createReportChartPng", "ReportManager.CreateChartPNG"),
		readDesc(OpListReportIDs, "listReportIds", "ReportManager.GetReportIds"),
		readDesc(OpGetReportCommonData, "getReportCommonData", "ReportManager.GetReportCommonData"),
		readDesc(OpGetReportConstantOutput, "getReportConstantOutput", "ReportManager.GetConstantOutputForReportType"),
		execDesc(OpRequestReportStats, "requestReportStatisticsData", DurationBounded, "ReportManager.RequestStatisticsData"),
		execDesc(OpCancelReportStats, "cancelReportStatisticsRequest", DurationBounded, "ReportManager.CancelStatisticsRequest"),
		readDesc(OpGetReportStatsData, "getReportStatisticsData", "ReportManager.GetStatisticsData"),
		execDesc(OpCollectReportStatsAsync, "collectReportStatisticsAsync", DurationAsyncAction, "ReportManager.CollectStatisticsAsync"),
		readDesc(OpCollectReportStatsGetData, "collectStatisticsAsyncGetData", "ReportManager.CollectStatisticsAsyncGetData"),
		execDesc(OpCancelCollectReportStats, "cancelCollectReportStatistics", DurationBounded, "ReportManager.CollectStatisticsAsyncCancel"),
		readDesc(OpGetReportFilterSettings, "getReportFilterSettings", "ReportManager.GetFilterSettings"),
		execDesc(OpCancelReportWaitSlaves, "cancelReportWaitingForSlaves", DurationBounded, "ReportManager.ExecuteReportAsyncCancelWaitingForSlaves"),
		updateDesc(OpResetReportStats, "resetReportStatisticsData", BlastRadiusServer, "ReportManager.ResetStatisticsData"),
	}
	// async_action descriptors require positive MaxWait.
	for i := range raw {
		if raw[i].Duration == DurationAsyncAction {
			raw[i].MaxWait = 120 * time.Second
		}
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
