package kscapi

import "context"

func (c *Client) GetDBSize(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodDatabaseGetDBSize, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDBDataSize(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodDatabaseGetDBDataSize, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDBEventsCount(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodDatabaseGetDBEventsCount, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsCloudSQL(ctx context.Context, budget *Budget, cloudType int) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodDatabaseIsCloudSQL, BuildDatabaseIsCloudSQL(cloudType), func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsLinuxSQL(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodDatabaseIsLinuxSQL, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) DatabaseInfoCheckBackupPath(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodDatabaseCheckBackupPath, serverEnsureMap(params))
}

func (c *Client) DatabaseInfoCheckBackupPath2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodDatabaseCheckBackupPath2, serverEnsureMap(params))
}

func (c *Client) DatabaseInfoCheckBackupCloudPath(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodDatabaseCheckBackupCloudPath, serverEnsureMap(params))
}

func (c *Client) DatabaseInfoCheckBackupCloudPath2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodDatabaseCheckBackupCloudPath2, serverEnsureMap(params))
}
