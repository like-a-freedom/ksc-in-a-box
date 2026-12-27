package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetCategoriesModificationCounter(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodFileCatGetModCounter, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFileCategorizerSyncID(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodFileCatGetSyncId, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFileCategoryRefPolicies(ctx context.Context, budget *Budget, catID int) ([]int64, error) {
	req, err := BuildFileCatGetRefPolicies(catID)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallRaw(ctx, budget, MethodFileCatGetRefPolicies, req, func(body []byte) error {
		var derr error
		out, derr = DecodeFileCatRefPoliciesRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteFileCategory(ctx context.Context, budget *Budget, catID int) error {
	req, err := BuildFileCatByID(catID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodFileCatDeleteCategory, req)
}

func (c *Client) FileCategorizer2CreateCategory(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodFileCatCreateCategory, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) FileCategorizer2GetCategory(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetCategory, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2GetCategoryByUUID(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetCategoryByUUID, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2UpdateCategory(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatUpdateCategory, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2ForceCategoryUpdate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatForceCategoryUpdate, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2DoStaticAnalysisAsync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatDoStaticAnalysisAsync, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2DoStaticAnalysisAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatDoStaticAnalysisAsync2, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2DoTestStaticAnalysisAsync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatDoTestStaticAnalysisAsync, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2DoTestStaticAnalysisAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatDoTestStaticAnalysis2, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2FinishStaticAnalysis(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatFinishStaticAnalysis, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2GetSerializedCategoryBody(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetSerializedBody, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2GetSerializedCategoryBody2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetSerializedBody2, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2GetFileMetadata(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetFileMetadata, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2GetFilesMetadata(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetFilesMetadata, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2GetFilesMetadataFromMSI(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatGetFilesMetadataFromMSI, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2CancelFileMetadataOperations(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodFileCatCancelFileMetadataOps, serverEnsureMap(params))
}

func (c *Client) FileCategorizer2AddExpressions(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatAddExpressions, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2UpdateExpressions(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatUpdateExpressions, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) FileCategorizer2DeleteExpression(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodFileCatDeleteExpression, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}
