package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) AcquireKnownMigrationProducts(ctx context.Context, budget *Budget) ([]MigrationProduct, error) {
	var out []MigrationProduct
	err := c.CallEnvelope(ctx, budget, MethodMigrationAcquireKnownProducts, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeMigrationProducts(env)
		return derr
	})
	return out, err
}

func (c *Client) MigrationDataExport(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMigrationExport, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MigrationDataCancelExport(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMigrationCancelExport, serverEnsureMap(params))
}

func (c *Client) MigrationDataImport(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMigrationImport, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
