package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (e *Events) SetNotificationSettings(ctx context.Context, settings map[string]any) error {
	return e.client.runExtOp(ctx, OpSetNotificationSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.SetNotificationDefaultSettings(ctx, b, settings)
	})
}

func (e *Events) TestNotification(ctx context.Context, notifType int, settings map[string]any) error {
	return e.client.runExtOp(ctx, OpTestNotification, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.TestNotification(ctx, b, notifType, settings)
	})
}

func (e *Events) SetNotificationLimits(ctx context.Context, limits map[string]any) error {
	return e.client.runExtOp(ctx, OpSetNotificationLimits, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.SetNotificationLimits(ctx, b, limits)
	})
}

func (e *Events) CreateProcessing(ctx context.Context, fields []string, order []kscapi.EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	var out string
	err := e.client.runExtOp(ctx, OpCreateEventProcessing, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.CreateEventProcessing(ctx, b, fields, order, lifetimeSec, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create event processing", err)
	}
	return out, nil
}

func (e *Events) CreateProcessing2(ctx context.Context, filter map[string]any, fields []string, order []kscapi.EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	var out string
	err := e.client.runExtOp(ctx, OpCreateEventProcessing2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.CreateEventProcessing2(ctx, b, filter, fields, order, lifetimeSec, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create event processing", err)
	}
	return out, nil
}

func (e *Events) CreateProcessingForHost(ctx context.Context, hostName, product, version string, fields []string, order []kscapi.EventOrderField, lifetimeSec int) (string, error) {
	var out string
	err := e.client.runExtOp(ctx, OpCreateEventProcForHost, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.CreateEventProcessingForHost(ctx, b, hostName, product, version, fields, order, lifetimeSec)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create event processing for host", err)
	}
	return out, nil
}

func (e *Events) CreateProcessingForHost2(ctx context.Context, hostName, product, version string, filter map[string]any, fields []string, order []kscapi.EventOrderField, lifetimeSec int) (string, error) {
	var out string
	err := e.client.runExtOp(ctx, OpCreateEventProcForHost2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.CreateEventProcessingForHost2(ctx, b, hostName, product, version, filter, fields, order, lifetimeSec)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create event processing for host", err)
	}
	return out, nil
}

func (e *Events) KillChain(ctx context.Context, hostID, elementID string) (kscapi.KillChainResult, error) {
	var out kscapi.KillChainResult
	err := e.client.runExtOp(ctx, OpGetKillChain, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetKillChainByIDs(ctx, b, hostID, elementID)
		return rerr
	})
	if err != nil {
		return kscapi.KillChainResult{}, upstreamError("could not read kill chain", err)
	}
	return out, nil
}

func (e *Events) KillChain2(ctx context.Context, hostID, productName, productVersion, elementID string) (kscapi.KillChainResult, error) {
	var out kscapi.KillChainResult
	err := e.client.runExtOp(ctx, OpGetKillChain2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetKillChainByIDs2(ctx, b, hostID, productName, productVersion, elementID)
		return rerr
	})
	if err != nil {
		return kscapi.KillChainResult{}, upstreamError("could not read kill chain", err)
	}
	return out, nil
}

func (e *Events) SetSiemSettings(ctx context.Context, params map[string]any) error {
	return e.client.runExtOp(ctx, OpSetSiemSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.SetSiemSettings(ctx, b, params)
	})
}

func (e *Events) TestSiemSettings(ctx context.Context, params map[string]any) error {
	return e.client.runExtOp(ctx, OpTestSiemSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.TestSiemSettings(ctx, b, params)
	})
}

func (e *Events) AllowSmsSenders(ctx context.Context, statuses map[string]any) error {
	return e.client.runExtOp(ctx, OpAllowSmsSenders, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.AllowSmsSenders(ctx, b, statuses)
	})
}

func (e *Events) RemoveSpam(ctx context.Context, ids []int64) error {
	return e.client.runExtOp(ctx, OpRemoveSpamEvents, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.RemoveSpamEvents(ctx, b, ids)
	})
}

func (e *Events) AddSpamExclusion(ctx context.Context, ids []int64) error {
	return e.client.runExtOp(ctx, OpAddSpamExclusion, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.AddSpamExclusion(ctx, b, ids)
	})
}

func (e *Events) RemoveSpamExclusion(ctx context.Context, ids []int64) error {
	return e.client.runExtOp(ctx, OpRemoveSpamExclusion, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.RemoveSpamExclusion(ctx, b, ids)
	})
}

func (e *Events) FindIncidents(ctx context.Context, filter string, fields []string, order []kscapi.EventOrderField, lifetimeSec int) (kscapi.IncidentSearchResult, error) {
	var out kscapi.IncidentSearchResult
	err := e.client.runExtOp(ctx, OpFindIncidents, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.FindIncidents(ctx, b, filter, fields, order, lifetimeSec)
		return rerr
	})
	if err != nil {
		return kscapi.IncidentSearchResult{}, upstreamError("could not find incidents", err)
	}
	return out, nil
}

func (e *Events) CreateIncident(ctx context.Context, data map[string]any) (int, error) {
	var out int
	err := e.client.runExtOp(ctx, OpCreateIncident, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.AddIncident(ctx, b, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create incident", err)
	}
	return out, nil
}

func (e *Events) UpdateIncident(ctx context.Context, id int, data map[string]any) error {
	return e.client.runExtOp(ctx, OpUpdateIncident, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return e.client.native.UpdateIncident(ctx, b, id, data)
	})
}

func (r *Reports) ListQueryIDs(ctx context.Context, qType kscapi.QueryType) ([]int, error) {
	var out []int
	err := r.client.runExtOp(ctx, OpListQueryIDs, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListQueryIDs(ctx, b, qType)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list query IDs", err)
	}
	return out, nil
}

func (r *Reports) ListQueriesByType(ctx context.Context, qType kscapi.QueryType) ([]kscapi.QueryRecord, error) {
	var out []kscapi.QueryRecord
	err := r.client.runExtOp(ctx, OpListQueriesByType, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListQueriesByType(ctx, b, qType)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list queries", err)
	}
	return out, nil
}

func (r *Reports) CreateQuery(ctx context.Context, qType kscapi.QueryType, data map[string]any) (int, error) {
	var out int
	err := r.client.runExtOp(ctx, OpCreateQuery, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.AddQuery(ctx, b, qType, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create query", err)
	}
	return out, nil
}

func (r *Reports) UpdateQuery(ctx context.Context, id int, data map[string]any) error {
	return r.client.runExtOp(ctx, OpUpdateQuery, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateQuery(ctx, b, id, data)
	})
}

func (r *Reports) ExportQuery(ctx context.Context, id int) ([]byte, error) {
	var out []byte
	err := r.client.runExtOp(ctx, OpExportQuery, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ExportQuery(ctx, b, id)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not export query", err)
	}
	return out, nil
}

func (r *Reports) ImportQuery(ctx context.Context, requiredType kscapi.QueryType, data []byte) (int, error) {
	var out int
	err := r.client.runExtOp(ctx, OpImportQuery, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ImportQuery(ctx, b, requiredType, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not import query", err)
	}
	return out, nil
}

func (r *Reports) TypeDetailedInfo(ctx context.Context, reportTypeID int) (kscapi.ReportTypeDetails, error) {
	var out kscapi.ReportTypeDetails
	err := r.client.runExtOp(ctx, OpGetReportTypeInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetReportTypeDetailedInfo(ctx, b, reportTypeID)
		return rerr
	})
	if err != nil {
		return kscapi.ReportTypeDetails{}, upstreamError("could not read report type info", err)
	}
	return out, nil
}

func (r *Reports) DefaultInfo(ctx context.Context, reportType int) (kscapi.ReportInfo, error) {
	var out kscapi.ReportInfo
	err := r.client.runExtOp(ctx, OpGetDefaultReportInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetDefaultReportInfo(ctx, b, reportType)
		return rerr
	})
	if err != nil {
		return kscapi.ReportInfo{}, upstreamError("could not read default report info", err)
	}
	return out, nil
}

func (r *Reports) Create(ctx context.Context, info map[string]any) (int, error) {
	var out int
	err := r.client.runExtOp(ctx, OpCreateReport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.AddReport(ctx, b, info)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create report", err)
	}
	return out, nil
}

func (r *Reports) Update(ctx context.Context, reportID int, info map[string]any) error {
	return r.client.runExtOp(ctx, OpUpdateReport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateReport(ctx, b, reportID, info)
	})
}

func (r *Reports) ExecuteAsync(ctx context.Context, reportID int, options map[string]any) (string, error) {
	var out string
	err := r.client.runExtOp(ctx, OpExecuteReportAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ExecuteReportAsync(ctx, b, reportID, options)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not execute report", err)
	}
	return out, nil
}

func (r *Reports) AsyncData(ctx context.Context, requestID string, chunkSize int) (kscapi.ReportChunk, error) {
	var out kscapi.ReportChunk
	err := r.client.runExtOp(ctx, OpGetReportAsyncData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ExecuteReportAsyncGetData(ctx, b, requestID, chunkSize)
		return rerr
	})
	if err != nil {
		return kscapi.ReportChunk{}, upstreamError("could not read report data", err)
	}
	return out, nil
}

func (r *Reports) CancelAsync(ctx context.Context, requestID string) error {
	return r.client.runExtOp(ctx, OpCancelReportAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.ExecuteReportAsyncCancel(ctx, b, requestID)
	})
}

func (r *Reports) CreateChartPNG(ctx context.Context, chartData, options map[string]any) ([]byte, error) {
	var out []byte
	err := r.client.runExtOp(ctx, OpCreateReportChartPNG, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.CreateChartPNG(ctx, b, chartData, options)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not create chart", err)
	}
	return out, nil
}

func (r *Reports) ListIDs(ctx context.Context) ([]int64, error) {
	var out []int64
	err := r.client.runExtOp(ctx, OpListReportIDs, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListReportIDs(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list report IDs", err)
	}
	return out, nil
}

func (r *Reports) CommonData(ctx context.Context, reportID int) (kscapi.ReportSummary, error) {
	var out kscapi.ReportSummary
	err := r.client.runExtOp(ctx, OpGetReportCommonData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetReportCommonData(ctx, b, reportID)
		return rerr
	})
	if err != nil {
		return kscapi.ReportSummary{}, upstreamError("could not read report common data", err)
	}
	return out, nil
}

func (r *Reports) ConstantOutput(ctx context.Context, reportType int, target kscapi.ReportXMLTarget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := r.client.runExtOp(ctx, OpGetReportConstantOutput, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetConstantOutputForReportType(ctx, b, reportType, target)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read constant report output", err)
	}
	return out, nil
}

func (r *Reports) RequestStatisticsData(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := r.client.runExtOp(ctx, OpRequestReportStats, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.RequestReportStatisticsData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not request report statistics", err)
	}
	return out, nil
}

func (r *Reports) CancelStatisticsRequest(ctx context.Context, requestID string) error {
	return r.client.runExtOp(ctx, OpCancelReportStats, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.CancelReportStatisticsRequest(ctx, b, requestID)
	})
}

func (r *Reports) StatisticsData(ctx context.Context, requestID string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := r.client.runExtOp(ctx, OpGetReportStatsData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetReportStatisticsData(ctx, b, requestID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read report statistics", err)
	}
	return out, nil
}

func (r *Reports) CollectStatisticsAsync(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := r.client.runExtOp(ctx, OpCollectReportStatsAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.CollectReportStatisticsAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not collect report statistics", err)
	}
	return out, nil
}

func (r *Reports) CollectStatisticsAsyncGetData(ctx context.Context, requestID string) (map[string]any, error) {
	var out map[string]jsontext.Value
	err := r.client.runExtOp(ctx, OpCollectReportStatsGetData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.CollectStatisticsAsyncGetData(ctx, b, requestID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read collected report statistics", err)
	}
	return decodeRawMap(out)
}

func (r *Reports) CancelCollectStatistics(ctx context.Context, requestID string) error {
	return r.client.runExtOp(ctx, OpCancelCollectReportStats, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.CollectReportStatisticsAsyncCancel(ctx, b, requestID)
	})
}

func (r *Reports) FilterSettings(ctx context.Context, reportID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := r.client.runExtOp(ctx, OpGetReportFilterSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetReportFilterSettings(ctx, b, reportID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read report filter settings", err)
	}
	return out, nil
}

func (r *Reports) CancelWaitingForSlaves(ctx context.Context, requestID string) error {
	return r.client.runExtOp(ctx, OpCancelReportWaitSlaves, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.ExecuteReportAsyncCancelWaitingForSlaves(ctx, b, requestID)
	})
}

func (r *Reports) ResetStatisticsData(ctx context.Context) error {
	return r.client.runExtOp(ctx, OpResetReportStats, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.ResetReportStatisticsData(ctx, b)
	})
}
