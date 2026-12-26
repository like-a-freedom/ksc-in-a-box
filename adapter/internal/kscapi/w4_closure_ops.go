package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

// --- Event notifications ---

func (c *Client) SetNotificationDefaultSettings(ctx context.Context, budget *Budget, settings map[string]any) error {
	req, err := BuildEventNotificationSetSettingsRequest(settings)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifSetDefaultSettings, req)
}

func (c *Client) TestNotification(ctx context.Context, budget *Budget, notifType int, settings map[string]any) error {
	req, err := BuildEventNotificationTestRequest(notifType, settings)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifTestNotification, req)
}

func (c *Client) SetNotificationLimits(ctx context.Context, budget *Budget, limits map[string]any) error {
	req, err := BuildSiemSettingsRequest(limits)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifSetNotificationLimits, req)
}

// --- Event processing factory ---

func (c *Client) CreateEventProcessing(ctx context.Context, budget *Budget, fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	req, err := BuildEventProcessingCreateRequest(fields, order, lifetimeSec, params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreate, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessing2(ctx context.Context, budget *Budget, filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	req, err := BuildEventProcessingCreate2Request(filter, fields, order, lifetimeSec, params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreate2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessingForHost(ctx context.Context, budget *Budget, hostName, product, version string, fields []string, order []EventOrderField, lifetimeSec int) (string, error) {
	req, err := BuildEventProcessingForHostRequest(hostName, product, version, fields, order, lifetimeSec)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreateForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessingForHost2(ctx context.Context, budget *Budget, hostName, product, version string, filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int) (string, error) {
	req, err := BuildEventProcessingForHost2Request(hostName, product, version, filter, fields, order, lifetimeSec)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreateForHost2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

// --- KillChain ---

func (c *Client) GetKillChainByIDs(ctx context.Context, budget *Budget, hostID, elementID string) (KillChainResult, error) {
	req, err := BuildKillChainGetByIDsRequest(hostID, elementID)
	if err != nil {
		return KillChainResult{}, err
	}
	var out KillChainResult
	err = c.CallRaw(ctx, budget, MethodKillChainGetByIDs, req, func(body []byte) error {
		var derr error
		out, derr = DecodeKillChainResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) GetKillChainByIDs2(ctx context.Context, budget *Budget, hostID, productName, productVersion, elementID string) (KillChainResult, error) {
	req, err := BuildKillChainGetByIDs2Request(hostID, productName, productVersion, elementID)
	if err != nil {
		return KillChainResult{}, err
	}
	var out KillChainResult
	err = c.CallRaw(ctx, budget, MethodKillChainGetByIDs2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeKillChainResponse(body)
		return derr
	})
	return out, err
}

// --- SIEM / SMS / Spam ---

func (c *Client) SetSiemSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	req, err := BuildSiemSettingsRequest(params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSiemExportSetSettings, req)
}

func (c *Client) TestSiemSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	req, err := BuildSiemSettingsRequest(params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSiemExportTestSettings, req)
}

func (c *Client) AllowSmsSenders(ctx context.Context, budget *Budget, statuses map[string]any) error {
	req, err := BuildSmsSendersAllowRequest(statuses)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSmsSendersAllow, req)
}

func (c *Client) RemoveSpamEvents(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsRemove, req)
}

func (c *Client) AddSpamExclusion(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsAddExclusion, req)
}

func (c *Client) RemoveSpamExclusion(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsRemoveExclusion, req)
}

// --- Incidents ---

func (c *Client) FindIncidents(ctx context.Context, budget *Budget, filter string, fields []string, order []EventOrderField, lifetimeSec int) (IncidentSearchResult, error) {
	req, err := BuildFindIncidentsRequest(filter, fields, order, lifetimeSec)
	if err != nil {
		return IncidentSearchResult{}, err
	}
	var out IncidentSearchResult
	err = c.CallRaw(ctx, budget, MethodHostGroupFindIncidents, req, func(body []byte) error {
		var derr error
		out, derr = DecodeFindIncidentsResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) AddIncident(ctx context.Context, budget *Budget, data map[string]any) (int, error) {
	req, err := BuildAddIncidentRequest(data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodHostGroupAddIncident, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateIncident(ctx context.Context, budget *Budget, id int, data map[string]any) error {
	req, err := BuildUpdateIncidentRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostGroupUpdateIncident, req)
}

// --- QueriesStorage ---

func (c *Client) ListQueryIDs(ctx context.Context, budget *Budget, qType QueryType) ([]int, error) {
	req, err := BuildQueriesByTypeRequest(qType)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallEnvelope(ctx, budget, MethodQueriesGetIds, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64SliceEnvelope(env)
		return derr
	})
	if err != nil {
		return nil, err
	}
	ids := make([]int, len(out))
	for i, v := range out {
		ids[i] = int(v)
	}
	return ids, nil
}

func (c *Client) ListQueriesByType(ctx context.Context, budget *Budget, qType QueryType) ([]QueryRecord, error) {
	req, err := BuildQueriesByTypeRequest(qType)
	if err != nil {
		return nil, err
	}
	var out []QueryRecord
	err = c.CallEnvelope(ctx, budget, MethodQueriesGetList, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeQueriesListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddQuery(ctx context.Context, budget *Budget, qType QueryType, data map[string]any) (int, error) {
	req, err := BuildAddQueryRequest(qType, data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodQueriesAdd, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateQuery(ctx context.Context, budget *Budget, id int, data map[string]any) error {
	req, err := BuildUpdateQueryRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodQueriesUpdate, req)
}

func (c *Client) ExportQuery(ctx context.Context, budget *Budget, id int) ([]byte, error) {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodQueriesExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBase64Envelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ImportQuery(ctx context.Context, budget *Budget, requiredType QueryType, data []byte) (int, error) {
	req, err := BuildImportQueryRequest(requiredType, data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodQueriesImport, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

// --- ReportManager ---

func (c *Client) GetReportTypeDetailedInfo(ctx context.Context, budget *Budget, reportTypeID int) (ReportTypeDetails, error) {
	req, err := BuildReportTypeDetailedInfoRequest(reportTypeID)
	if err != nil {
		return ReportTypeDetails{}, err
	}
	var out ReportTypeDetails
	err = c.CallEnvelope(ctx, budget, MethodReportGetTypeDetailedInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportTypeDetailedInfoEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDefaultReportInfo(ctx context.Context, budget *Budget, reportType int) (ReportInfo, error) {
	req, err := BuildReportByTypeRequest(reportType)
	if err != nil {
		return ReportInfo{}, err
	}
	var out ReportInfo
	err = c.CallEnvelope(ctx, budget, MethodReportGetDefaultInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportInfoEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddReport(ctx context.Context, budget *Budget, info map[string]any) (int, error) {
	req, err := BuildReportAddRequest(info)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodReportAdd, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateReport(ctx context.Context, budget *Budget, reportID int, info map[string]any) error {
	req, err := BuildReportUpdateRequest(reportID, info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportUpdate, req)
}

func (c *Client) ExecuteReportAsync(ctx context.Context, budget *Budget, reportID int, options map[string]any) (string, error) {
	req, err := BuildReportExecuteAsyncRequest(reportID, options)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodReportExecuteAsync, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportRequestIDResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ExecuteReportAsyncGetData(ctx context.Context, budget *Budget, requestID string, chunkSize int) (ReportChunk, error) {
	req, err := BuildReportExecuteAsyncGetDataRequest(requestID, chunkSize)
	if err != nil {
		return ReportChunk{}, err
	}
	var out ReportChunk
	err = c.CallRaw(ctx, budget, MethodReportExecuteAsyncGetData, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportExecuteAsyncGetDataResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ExecuteReportAsyncCancel(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildReportRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportExecuteAsyncCancel, req)
}

func (c *Client) CreateChartPNG(ctx context.Context, budget *Budget, chartData, options map[string]any) ([]byte, error) {
	req, err := BuildReportCreateChartPNGRequest(chartData, options)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallRaw(ctx, budget, MethodReportCreateChartPNG, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportCreateChartPNGResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ListReportIDs(ctx context.Context, budget *Budget) ([]int64, error) {
	var out []int64
	err := c.CallEnvelope(ctx, budget, MethodReportGetIds, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64SliceEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetReportCommonData(ctx context.Context, budget *Budget, reportID int) (ReportSummary, error) {
	req, err := BuildReportByIDRequest(reportID)
	if err != nil {
		return ReportSummary{}, err
	}
	var out ReportSummary
	err = c.CallEnvelope(ctx, budget, MethodReportGetCommonData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportCommonDataEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetConstantOutputForReportType(ctx context.Context, budget *Budget, reportType int, target ReportXMLTarget) (map[string]jsontext.Value, error) {
	req, err := BuildReportConstantOutputRequest(reportType, target)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodReportGetConstantOutput, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RequestReportStatisticsData(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	req, err := BuildReportStatsParamsRequest(params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodReportRequestStats, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportRequestIDResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CancelReportStatisticsRequest(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildReportRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportCancelStatsRequest, req)
}

func (c *Client) GetReportStatisticsData(ctx context.Context, budget *Budget, requestID string) (map[string]jsontext.Value, error) {
	req, err := BuildReportRequestIDRequest(requestID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, MethodReportGetStatsData, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportStatsResultResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CollectReportStatisticsAsync(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	req, err := BuildReportStatsParamsRequest(params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodReportCollectStatsAsync, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportCollectStatsRequestIDResponse(body)
		return derr
	})
	return out, err
}

// CollectStatisticsAsyncGetData reads the finished result of
// CollectStatisticsAsync (raw out-parameter pResultData).
func (c *Client) CollectStatisticsAsyncGetData(ctx context.Context, budget *Budget, requestID string) (map[string]jsontext.Value, error) {
	req, err := BuildReportCollectStatsRequestIDRequest(requestID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, MethodReportCollectStatsGetData, req, func(body []byte) error {
		var derr error
		out, derr = DecodeReportStatsResultResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CollectReportStatisticsAsyncCancel(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildReportCollectStatsRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportCollectStatsCancel, req)
}

func (c *Client) GetReportFilterSettings(ctx context.Context, budget *Budget, reportID int) (map[string]jsontext.Value, error) {
	req, err := BuildReportByIDRequest(reportID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodReportGetFilterSettings, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ExecuteReportAsyncCancelWaitingForSlaves(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildReportRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportCancelWaitSlaves, req)
}

func (c *Client) ResetReportStatisticsData(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, MethodReportResetStatsData, map[string]any{})
}
