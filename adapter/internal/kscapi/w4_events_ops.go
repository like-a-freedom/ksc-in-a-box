package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

func (c *Client) GetNotificationDefaultSettings(ctx context.Context, budget *Budget) (NotificationSettings, error) {
	var out NotificationSettings
	err := c.CallEnvelope(ctx, budget, MethodEventNotifGetDefaultSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeNotificationSettingsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetNotificationLimits(ctx context.Context, budget *Budget) (NotificationLimits, error) {
	var out NotificationLimits
	err := c.CallEnvelope(ctx, budget, MethodEventNotifGetNotificationLimits, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeNotificationLimitsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetSiemSettings(ctx context.Context, budget *Budget) (SiemSettings, error) {
	var out SiemSettings
	err := c.CallEnvelope(ctx, budget, MethodSiemExportGetSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeSiemSettingsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) HasAllowedSmsSenders(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodSmsSendersHasAllowed, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetSpamEventsList(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSpamEventsGetList, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeSpamListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteIncident(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildDeleteIncidentRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostGroupDeleteIncident, req)
}

func (c *Client) ListQueries(ctx context.Context, budget *Budget, qType QueryType) ([]QueryRecord, error) {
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

func (c *Client) GetQuery(ctx context.Context, budget *Budget, id int) (QueryRecord, error) {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return QueryRecord{}, err
	}
	var out QueryRecord
	err = c.CallEnvelope(ctx, budget, MethodQueriesGet, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeQueryEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteQuery(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodQueriesDelete, req)
}

func (c *Client) ListReportTypes(ctx context.Context, budget *Budget) ([]ReportTypeSummary, error) {
	var out []ReportTypeSummary
	err := c.CallEnvelope(ctx, budget, MethodReportEnumTypes, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportTypesEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListReports(ctx context.Context, budget *Budget) ([]ReportSummary, error) {
	var out []ReportSummary
	err := c.CallEnvelope(ctx, budget, MethodReportEnumReports, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportsListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetReportInfo(ctx context.Context, budget *Budget, reportID int) (ReportInfo, error) {
	req, err := BuildReportByIDRequest(reportID)
	if err != nil {
		return ReportInfo{}, err
	}
	var out ReportInfo
	err = c.CallEnvelope(ctx, budget, MethodReportGetInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeReportInfoEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteReport(ctx context.Context, budget *Budget, reportID int) error {
	req, err := BuildReportByIDRequest(reportID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodReportRemove, req)
}

func (c *Client) GetAvailableDashboards(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodReportGetAvailableDash, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
