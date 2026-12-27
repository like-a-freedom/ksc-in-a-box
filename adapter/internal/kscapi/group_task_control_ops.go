package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) ExportTask(ctx context.Context, budget *Budget, taskID string) ([]byte, error) {
	req, err := BuildGroupTaskExportRequest(taskID)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodGroupTaskExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeExportTaskEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RequestTaskStatistics(ctx context.Context, budget *Budget, taskIDs []string) error {
	req, err := BuildGroupTaskRequestStatisticsRequest(taskIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodGroupTaskRequestStatistics, req)
}

func (c *Client) GetTaskByRevision(ctx context.Context, budget *Budget, objID int64, revision int) (map[string]jsontext.Value, error) {
	req, err := BuildGroupTaskGetByRevisionRequest(objID, revision)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodGroupTaskGetByRevision, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RestoreTaskFromRevision(ctx context.Context, budget *Budget, objID int64, revision int) error {
	req, err := BuildGroupTaskRestoreFromRevisionRequest(objID, revision)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodGroupTaskRestoreFromRevision, req)
}

func (c *Client) ImportTask(ctx context.Context, budget *Budget, blob []byte, extraData map[string]any) (TaskImportResult, error) {
	req, err := BuildGroupTaskImportRequest(blob, extraData)
	if err != nil {
		return TaskImportResult{}, err
	}
	var out TaskImportResult
	err = c.CallRaw(ctx, budget, MethodGroupTaskImport, req, func(body []byte) error {
		var derr error
		out, derr = DecodeImportTaskRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) CommitImportedTask(ctx context.Context, budget *Budget, importID string, commit bool) (string, error) {
	req, err := BuildGroupTaskCommitImportRequest(importID, commit)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodGroupTaskCommitImport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetValEnvelope(env)
		return derr
	})
	return out, err
}
