package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Facades for W2 Tasks, W3 Policies, W4 Events/Incidents/Reports.
type Tasks struct{ client *Client }
type Policies struct{ client *Client }
type Events struct{ client *Client }
type Incidents struct{ client *Client }
type Reports struct{ client *Client }

func (c *Client) Tasks() *Tasks         { return &Tasks{client: c} }
func (c *Client) Policies() *Policies   { return &Policies{client: c} }
func (c *Client) Events() *Events       { return &Events{client: c} }
func (c *Client) Incidents() *Incidents { return &Incidents{client: c} }
func (c *Client) Reports() *Reports     { return &Reports{client: c} }

// --- W2 Tasks ---

func (t *Tasks) Get(ctx context.Context, taskID string) (kscapi.W2TaskSummary, error) {
	var out kscapi.W2TaskSummary
	err := t.client.runExtOp(ctx, OpGetTask, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTask(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.W2TaskSummary{}, upstreamError("could not get task", err)
	}
	return out, nil
}

func (t *Tasks) Stats(ctx context.Context, taskID string) (kscapi.W2TaskStatistics, error) {
	var out kscapi.W2TaskStatistics
	err := t.client.runExtOp(ctx, OpGetTaskStats, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskStatistics(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.W2TaskStatistics{}, upstreamError("could not get task statistics", err)
	}
	return out, nil
}

func (t *Tasks) Run(ctx context.Context, taskID string) error {
	return t.client.runExtOp(ctx, OpRunTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.RunTask(ctx, b, taskID)
	})
}

func (t *Tasks) Suspend(ctx context.Context, taskID string) error {
	return t.client.runExtOp(ctx, OpSuspendTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SuspendTask(ctx, b, taskID)
	})
}

func (t *Tasks) Resume(ctx context.Context, taskID string) error {
	return t.client.runExtOp(ctx, OpResumeTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ResumeTask(ctx, b, taskID)
	})
}

func (t *Tasks) Cancel(ctx context.Context, taskID string) error {
	return t.client.runExtOp(ctx, OpCancelTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.CancelTask(ctx, b, taskID)
	})
}

func (t *Tasks) Delete(ctx context.Context, taskID string) error {
	return t.client.runExtOp(ctx, OpDeleteTask, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteTask(ctx, b, taskID)
	})
}

func (t *Tasks) GroupID(ctx context.Context, taskID string) (int64, error) {
	var id int64
	err := t.client.runExtOp(ctx, OpGetTaskGroup, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		id, rerr = t.client.native.GetTaskGroup(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get task group", err)
	}
	return id, nil
}

func (t *Tasks) Export(ctx context.Context, taskID string) ([]byte, error) {
	var out []byte
	err := t.client.runExtOp(ctx, OpExportTask, ImpactRead, 1<<20, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ExportTask(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not export task", err)
	}
	return out, nil
}

// --- W3 Policies ---

func (p *Policies) ListForGroup(ctx context.Context, groupRef GroupRef) ([]kscapi.PolicyData, error) {
	if p == nil || p.client == nil {
		return nil, configError("policy operations require a configured client", nil)
	}
	var out []kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpListGroupPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		gid, rerr := p.client.resolveGroupID(ctx, b, trace.ID, groupRef)
		if rerr != nil {
			return rerr
		}
		out, rerr = p.client.native.ListPoliciesForGroup(ctx, b, int64(gid))
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list group policies", err)
	}
	return out, nil
}

func (p *Policies) ListEffectiveForGroup(ctx context.Context, groupRef GroupRef) ([]kscapi.PolicyData, error) {
	if p == nil || p.client == nil {
		return nil, configError("policy operations require a configured client", nil)
	}
	var out []kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpListEffectiveGroupPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		gid, rerr := p.client.resolveGroupID(ctx, b, trace.ID, groupRef)
		if rerr != nil {
			return rerr
		}
		out, rerr = p.client.native.ListEffectivePoliciesForGroup(ctx, b, int64(gid))
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list effective group policies", err)
	}
	return out, nil
}

func (p *Policies) Get(ctx context.Context, policyID int64) (kscapi.PolicyData, error) {
	var out kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpGetPolicy, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyData(ctx, b, policyID)
		return rerr
	})
	if err != nil {
		return kscapi.PolicyData{}, upstreamError("could not get policy", err)
	}
	return out, nil
}

func (p *Policies) Delete(ctx context.Context, policyID int64) error {
	return p.client.runExtOp(ctx, OpDeletePolicy, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.DeletePolicy(ctx, b, policyID)
	})
}

func (p *Policies) SetActive(ctx context.Context, policyID int64, active bool) error {
	return p.client.runExtOp(ctx, OpSetPolicyActive, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.MakePolicyActive(ctx, b, policyID, active)
	})
}

func (p *Policies) MakeRoaming(ctx context.Context, policyID int64) error {
	return p.client.runExtOp(ctx, OpMakePolicyRoaming, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.MakePolicyRoaming(ctx, b, policyID)
	})
}

func (p *Policies) Outbreak(ctx context.Context) ([]kscapi.OutbreakPolicy, error) {
	var out []kscapi.OutbreakPolicy
	err := p.client.runExtOp(ctx, OpGetOutbreakPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetOutbreakPolicies(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read outbreak policies", err)
	}
	return out, nil
}

func (p *Policies) ListProfiles(ctx context.Context, policyID, revision int64) ([]string, error) {
	var out []string
	err := p.client.runExtOp(ctx, OpListPolicyProfiles, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ListPolicyProfiles(ctx, b, policyID, revision)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list policy profiles", err)
	}
	return out, nil
}

func (p *Policies) DeleteProfile(ctx context.Context, policyID int64, name string) error {
	return p.client.runExtOp(ctx, OpDeletePolicyProfile, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.DeletePolicyProfile(ctx, b, policyID, name)
	})
}

// --- W4 Events / Incidents / Reports ---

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

func (e *Events) SpamList(ctx context.Context) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := e.client.runExtOp(ctx, OpGetSpamList, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = e.client.native.GetSpamEventsList(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list spam events", err)
	}
	return out, nil
}

func (i *Incidents) Delete(ctx context.Context, id int) error {
	return i.client.runExtOp(ctx, OpDeleteIncident, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return i.client.native.DeleteIncident(ctx, b, id)
	})
}

func (r *Reports) GetQuery(ctx context.Context, id int) (kscapi.QueryRecord, error) {
	var out kscapi.QueryRecord
	err := r.client.runExtOp(ctx, OpGetQuery, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetQuery(ctx, b, id)
		return rerr
	})
	if err != nil {
		return kscapi.QueryRecord{}, upstreamError("could not get query", err)
	}
	return out, nil
}

func (r *Reports) DeleteQuery(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteQuery, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteQuery(ctx, b, id)
	})
}

func (r *Reports) ListTypes(ctx context.Context) ([]kscapi.ReportTypeSummary, error) {
	var out []kscapi.ReportTypeSummary
	err := r.client.runExtOp(ctx, OpListReportTypes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListReportTypes(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list report types", err)
	}
	return out, nil
}

func (r *Reports) List(ctx context.Context) ([]kscapi.ReportSummary, error) {
	var out []kscapi.ReportSummary
	err := r.client.runExtOp(ctx, OpListReports, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListReports(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list reports", err)
	}
	return out, nil
}

func (r *Reports) Get(ctx context.Context, id int) (kscapi.ReportInfo, error) {
	var out kscapi.ReportInfo
	err := r.client.runExtOp(ctx, OpGetReport, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetReportInfo(ctx, b, id)
		return rerr
	})
	if err != nil {
		return kscapi.ReportInfo{}, upstreamError("could not get report", err)
	}
	return out, nil
}

func (r *Reports) Delete(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteReport, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteReport(ctx, b, id)
	})
}

func (r *Reports) Dashboards(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := r.client.runExtOp(ctx, OpListDashboards, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetAvailableDashboards(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list dashboards", err)
	}
	return out, nil
}
