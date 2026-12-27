package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
	"strings"
)

func (t *Tasks) Get(ctx context.Context, taskID string) (kscapi.TaskSummary, error) {
	var out kscapi.TaskSummary
	err := t.client.runExtOp(ctx, OpGetTask, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTask(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.TaskSummary{}, upstreamError("could not get task", err)
	}
	return out, nil
}

func (t *Tasks) Stats(ctx context.Context, taskID string) (kscapi.TaskStatistics, error) {
	var out kscapi.TaskStatistics
	err := t.client.runExtOp(ctx, OpGetTaskStats, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskStatistics(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.TaskStatistics{}, upstreamError("could not get task statistics", err)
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

func (t *Tasks) RequestStatistics(ctx context.Context, taskIDs []string) error {
	return t.client.runExtOp(ctx, OpRequestTaskStatistics, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.RequestTaskStatistics(ctx, b, taskIDs)
	})
}

func (t *Tasks) GetByRevision(ctx context.Context, objID int64, revision int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpGetTaskByRevision, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskByRevision(ctx, b, objID, revision)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read task revision", err)
	}
	return out, nil
}

func (t *Tasks) RestoreFromRevision(ctx context.Context, objID int64, revision int) error {
	return t.client.runExtOp(ctx, OpRestoreTaskFromRevision, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.RestoreTaskFromRevision(ctx, b, objID, revision)
	})
}

func (t *Tasks) Import(ctx context.Context, blob []byte, extraData map[string]any) (kscapi.TaskImportResult, error) {
	var out kscapi.TaskImportResult
	err := t.client.runExtOp(ctx, OpImportTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ImportTask(ctx, b, blob, extraData)
		return rerr
	})
	if err != nil {
		return kscapi.TaskImportResult{}, upstreamError("could not import task", err)
	}
	return out, nil
}

func (t *Tasks) CommitImport(ctx context.Context, importID string, commit bool) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpCommitImportedTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.CommitImportedTask(ctx, b, importID, commit)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not commit imported task", err)
	}
	return out, nil
}

func (t *Tasks) GetHostTaskData(ctx context.Context, serverObjID, taskID string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpGetHostTaskData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetHostTaskData(ctx, b, serverObjID, taskID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read host task data", err)
	}
	return out, nil
}

func (t *Tasks) CreateHostTask(ctx context.Context, serverObjID string, data map[string]any) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpCreateHostTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.AddHostTask(ctx, b, serverObjID, data)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create host task", err)
	}
	return out, nil
}

func (t *Tasks) UpdateHostTask(ctx context.Context, serverObjID, taskID string, data map[string]any) error {
	return t.client.runExtOp(ctx, OpUpdateHostTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateHostTask(ctx, b, serverObjID, taskID, data)
	})
}

func (t *Tasks) DeleteHostTask(ctx context.Context, serverObjID, taskID string) error {
	return t.client.runExtOp(ctx, OpDeleteHostTask, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteHostTask(ctx, b, serverObjID, taskID)
	})
}

func (t *Tasks) SetHostTaskStartEvent(ctx context.Context, serverObjID, taskID string, data map[string]any) error {
	return t.client.runExtOp(ctx, OpSetHostTaskStartEvent, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetHostTaskStartEvent(ctx, b, serverObjID, taskID, data)
	})
}

func (t *Tasks) GetHostTaskStartEvent(ctx context.Context, serverObjID, taskID string) (kscapi.TaskStartEvent, error) {
	var out kscapi.TaskStartEvent
	err := t.client.runExtOp(ctx, OpGetHostTaskStartEvent, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetHostTaskStartEvent(ctx, b, serverObjID, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.TaskStartEvent{}, upstreamError("could not read host task start event", err)
	}
	return out, nil
}

func (t *Tasks) Stats2(ctx context.Context, taskID string) (kscapi.TaskStatistics, error) {
	var out kscapi.TaskStatistics
	err := t.client.runExtOp(ctx, OpGetTaskStats2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskStatistics2(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.TaskStatistics{}, upstreamError("could not get task statistics", err)
	}
	return out, nil
}

func (t *Tasks) HistoryIterator(ctx context.Context, req kscapi.TaskHistoryRequest) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpGetTaskHistory, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskHistoryIterator(ctx, b, req)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not read task history", err)
	}
	return out, nil
}

func (t *Tasks) GetData(ctx context.Context, taskID string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpGetTaskData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskData(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read task data", err)
	}
	return out, nil
}

func (t *Tasks) Create(ctx context.Context, data map[string]any) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpCreateTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.AddTask(ctx, b, data)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create task", err)
	}
	return out, nil
}

func (t *Tasks) Update(ctx context.Context, taskID string, data map[string]any) error {
	return t.client.runExtOp(ctx, OpUpdateTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateTask(ctx, b, taskID, data)
	})
}

func (t *Tasks) AddHost(ctx context.Context, taskID, hostName string) error {
	if strings.TrimSpace(hostName) == "" {
		return apiError(ErrInvalidRequest, "host_name is required", nil)
	}
	return t.client.runExtOp(ctx, OpAddHostToTask, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.AddHostToTask(ctx, b, taskID, hostName)
	})
}

func (t *Tasks) SetStartEvent(ctx context.Context, taskID string, data map[string]any) error {
	return t.client.runExtOp(ctx, OpSetTaskStartEvent, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetTaskStartEvent(ctx, b, taskID, data)
	})
}

func (t *Tasks) GetStartEvent(ctx context.Context, taskID string) (kscapi.TaskStartEvent, error) {
	var out kscapi.TaskStartEvent
	err := t.client.runExtOp(ctx, OpGetTaskStartEvent, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetTaskStartEvent(ctx, b, taskID)
		return rerr
	})
	if err != nil {
		return kscapi.TaskStartEvent{}, upstreamError("could not read task start event", err)
	}
	return out, nil
}

func (t *Tasks) ListForDevice(ctx context.Context, ref DeviceRef) ([]string, error) {
	if t == nil || t.client == nil {
		return nil, configError("task operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(t.client.key, t.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []string
	err = t.client.runExtOp(ctx, OpListDeviceTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetAllTasksOfHost(ctx, b, "", hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list device tasks", err)
	}
	return out, nil
}

func (t *Tasks) ResolveID(ctx context.Context, prtsTaskID string) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpResolveTaskID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ResolveTaskID(ctx, b, prtsTaskID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not resolve task id", err)
	}
	return out, nil
}

func (t *Tasks) UpdateCredPasswords(ctx context.Context, req kscapi.UpdateCredPasswordsRequest) (string, error) {
	var out string
	err := t.client.runExtOp(ctx, OpUpdateCredPasswords, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.UpdateCredPasswords(ctx, b, req)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not update credential passwords", err)
	}
	return out, nil
}

func (t *Tasks) CancelCredUpdate(ctx context.Context, requestID string) error {
	return t.client.runExtOp(ctx, OpCancelCredUpdate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.CancelUpdateCredPasswords(ctx, b, requestID)
	})
}
