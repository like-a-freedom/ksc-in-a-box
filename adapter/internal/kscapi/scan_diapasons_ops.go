package kscapi

import (
	"context"
)

func (c *Client) GetScanDiapason(ctx context.Context, budget *Budget, id int, fields []string) (ScanDiapason, error) {
	if len(fields) == 0 {
		fields = DefaultDiapasonFields
	}
	req, err := BuildScanGetDiapasonRequest(id, fields)
	if err != nil {
		return ScanDiapason{}, err
	}
	var out ScanDiapason
	err = c.CallEnvelope(ctx, budget, MethodScanGetDiapason, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeScanDiapason(env)
		return derr
	})
	return out, err
}

func (c *Client) AddScanDiapason(ctx context.Context, budget *Budget, in ScanDiapasonInput) (ScanDiapasonWriteResult, error) {
	req, err := BuildScanAddDiapasonRequest(in)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	var out ScanDiapasonWriteResult
	err = c.CallRaw(ctx, budget, MethodScanAddDiapason, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAddDiapasonResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) RemoveScanDiapason(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildScanRemoveDiapasonRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodScanRemoveDiapason, req)
}

func (c *Client) ListScanDiapasons(ctx context.Context, budget *Budget, traceID [16]byte, fields []string) ([]ScanDiapason, error) {
	if len(fields) == 0 {
		fields = DefaultDiapasonFields
	}
	req, err := BuildScanGetDiapasonsRequest(fields, 60)
	if err != nil {
		return nil, err
	}
	rows, _, err := readFullAccessor(c, ctx, budget, traceID, MethodScanGetDiapasons, req, 1000, DecodeScanDiapasonChunk)
	return rows, err
}

func (c *Client) UpdateScanDiapason(ctx context.Context, budget *Budget, id int, in ScanDiapasonInput) (ScanDiapasonWriteResult, error) {
	req, err := BuildScanUpdateDiapasonRequest(id, in)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	var out ScanDiapasonWriteResult
	err = c.CallRaw(ctx, budget, MethodScanUpdateDiapason, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUpdateDiapasonResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) NotifyDpnsTask(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, MethodScanNotifyDpnsTask, BuildScanNotifyDpnsTaskRequest())
}
