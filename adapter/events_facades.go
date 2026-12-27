package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (e *Events) NotificationSettings(ctx context.Context) (kscapi.NotificationSettings, error) {
	var out kscapi.NotificationSettings
	err := e.client.runExtOp(ctx, OpGetNotificationSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetNotificationDefaultSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.NotificationSettings{}, upstreamError("could not read notification settings", err)
	}
	return out, nil
}

func (e *Events) NotificationLimits(ctx context.Context) (kscapi.NotificationLimits, error) {
	var out kscapi.NotificationLimits
	err := e.client.runExtOp(ctx, OpGetNotificationLimits, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetNotificationLimits(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.NotificationLimits{}, upstreamError("could not read notification limits", err)
	}
	return out, nil
}

func (e *Events) SiemSettings(ctx context.Context) (kscapi.SiemSettings, error) {
	var out kscapi.SiemSettings
	err := e.client.runExtOp(ctx, OpGetSiemSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetSiemSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.SiemSettings{}, upstreamError("could not read SIEM settings", err)
	}
	return out, nil
}

func (e *Events) HasAllowedSmsSenders(ctx context.Context) (bool, error) {
	var out bool
	err := e.client.runExtOp(ctx, OpGetSmsSendersAllowed, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.HasAllowedSmsSenders(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not read SMS senders status", err)
	}
	return out, nil
}

func (e *Events) SpamList(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := e.client.runExtOp(ctx, OpGetSpamList, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetSpamEventsList(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list spam events", err)
	}
	return decodeRawSlice(out)
}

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
