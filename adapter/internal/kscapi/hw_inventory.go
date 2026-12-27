package kscapi

import "context"

const (
	MethodHWInvAddObject           = "/api/v1.0/HWInvStorage.AddHWInvObject"
	MethodHWInvSetObject           = "/api/v1.0/HWInvStorage.SetHWInvObject"
	MethodHWInvDelObject           = "/api/v1.0/HWInvStorage.DelHWInvObject"
	MethodHWInvSetWriteOffFlag     = "/api/v1.0/HWInvStorage.SetWriteOffFlag"
	MethodHWInvSetProcessingRules  = "/api/v1.0/HWInvStorage.SetProcessingRules"
	MethodHWInvImport              = "/api/v1.0/HWInvStorage.ImportHWInvStorage2"
	MethodHWInvImportCancel        = "/api/v1.0/HWInvStorage.ImportHWInvStorageCancel"
	MethodHWInvDelObject2          = "/api/v1.0/HWInvStorage.DelHWInvObject2"
	MethodHWInvSetCorpFlag2        = "/api/v1.0/HWInvStorage.SetCorpFlag2"
	MethodHWInvSetWriteOffFlag2    = "/api/v1.0/HWInvStorage.SetWriteOffFlag2"
	MethodHWInvAddDynColumn        = "/api/v1.0/HWInvStorage.AddDynColumn"
	MethodHWInvDelDynColumn        = "/api/v1.0/HWInvStorage.DelDynColumn"
	MethodInvSetObservedApps       = "/api/v1.0/InventoryApi.SetObservedApps"
	MethodInvDeleteUninstalledApps = "/api/v1.0/InventoryApi.DeleteUninstalledApps"
)

func (c *Client) AddHWInvObject(ctx context.Context, budget *Budget, params map[string]any) (int, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodHWInvAddObject, params)
	if err != nil {
		return 0, err
	}
	return DecodeIntRetVal(Envelope{PxgRetVal: v})
}

func (c *Client) SetHWInvObject(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHWInvSetObject, ensureMap(params))
}

func (c *Client) DelHWInvObject(ctx context.Context, budget *Budget, objID int) error {
	return c.CallAck(ctx, budget, MethodHWInvDelObject, map[string]any{"nObjId": objID})
}

func (c *Client) SetHWInvWriteOffFlag(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetWriteOffFlag, map[string]any{"nObjId": objID, "bWriteOff": flag})
}

func (c *Client) SetHWInvProcessingRules(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHWInvSetProcessingRules, ensureMap(params))
}

func (c *Client) ImportHWInvStorage(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodHWInvImport, params)
	if err != nil {
		return "", err
	}
	s, _, _, derr := decodeAttribute[string](v)
	if derr != nil {
		return "", derr
	}
	return s, nil
}

func (c *Client) ImportHWInvStorageCancel(ctx context.Context, budget *Budget, requestID string) error {
	return c.CallAck(ctx, budget, MethodHWInvImportCancel, map[string]any{"wstrAsyncId": requestID})
}

func (c *Client) DelHWInvObject2(ctx context.Context, budget *Budget, objIDs []int) error {
	return c.CallAck(ctx, budget, MethodHWInvDelObject2, map[string]any{"vecObjIds": objIDs})
}

func (c *Client) SetHWInvCorpFlag2(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetCorpFlag2, map[string]any{"nObjId": objID, "bCorp": flag})
}

func (c *Client) SetHWInvWriteOffFlag2(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetWriteOffFlag2, map[string]any{"nObjId": objID, "bWriteOff": flag})
}

func (c *Client) AddHWInvDynColumn(ctx context.Context, budget *Budget, name string) error {
	return c.CallAck(ctx, budget, MethodHWInvAddDynColumn, map[string]any{"wstrDynColName": name})
}

func (c *Client) DelHWInvDynColumn(ctx context.Context, budget *Budget, columnID string) error {
	return c.CallAck(ctx, budget, MethodHWInvDelDynColumn, map[string]any{"wstrDynColId": columnID})
}

func (c *Client) ExportHWInvStorage2(ctx context.Context, budget *Budget, exportType HWInvExportType) (string, error) {
	req, err := BuildExportHWInvStorage2Request(exportType)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodExportHWInvStorage2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeExportHWInvStorage2Response(env)
		return derr
	})
	return out, err
}

func (c *Client) ExportHWInvStorageGetData(ctx context.Context, budget *Budget, asyncID string, maxBytes int) (HWInvExportChunk, error) {
	req, err := BuildExportHWInvStorageGetDataRequest(asyncID, maxBytes)
	if err != nil {
		return HWInvExportChunk{}, err
	}
	var out HWInvExportChunk
	err = c.CallRaw(ctx, budget, MethodExportHWInvStorageGetData, req, func(body []byte) error {
		var derr error
		out, derr = DecodeExportHWInvStorageGetDataResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ExportHWInvStorageCancel(ctx context.Context, budget *Budget, asyncID string) error {
	return c.CallAck(ctx, budget, MethodExportHWInvStorageCancel, map[string]any{"wstrAsyncId": asyncID})
}

func (c *Client) SetObservedApps(ctx context.Context, budget *Budget, apps []string) error {
	return c.CallAck(ctx, budget, MethodInvSetObservedApps, map[string]any{"vecObservedApps": apps})
}

func (c *Client) DeleteUninstalledApps(ctx context.Context, budget *Budget, apps []string) error {
	return c.CallAck(ctx, budget, MethodInvDeleteUninstalledApps, map[string]any{"vecApps": apps})
}
