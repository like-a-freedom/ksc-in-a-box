package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) CheckMdmPkiEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodMdmCertCheckPkiEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMdmIssuanceSettings(ctx context.Context, budget *Budget) ([]MdmIssuanceSettings, error) {
	var out []MdmIssuanceSettings
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetIssuanceSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeMdmIssuanceSettings(env)
		return derr
	})
	return out, err
}

func (c *Client) MdmCertCtrlSetCertificateAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodMdmCertSetCertificateAsync2, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) MdmCertCtrlCancelSetCertificate2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertCancelSetCertificate2, serverEnsureMap(params))
}

func (c *Client) MdmCertCtrlGeneratePackageAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodMdmCertGeneratePackageAsync2, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) MdmCertCtrlCancelGeneratePackage2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertCancelGeneratePackage2, serverEnsureMap(params))
}

func (c *Client) MdmCertCtrlRenewCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertRenewCertificate, serverEnsureMap(params))
}

func (c *Client) MdmCertCtrlSetCertificateTag(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertSetCertificateTag, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlGetRestoreData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodMdmCertGetRestoreData, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) MdmCertCtrlDeleteCertificates(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertDeleteCertificates, serverEnsureMap(params))
}

func (c *Client) MdmCertCtrlGetCertificatePublic(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetCertificatePublic, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlCheckPkiAccount(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertCheckPkiAccount, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlGetPkiTemplates(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetPkiTemplates, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlGetPkiTemplatesByEKU(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetPkiTemplatesByEKU, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlUpdateIssuanceSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertUpdateIssuanceSettings, serverEnsureMap(params))
}

func (c *Client) MdmCertCtrlGetIssuanceSettingsByType(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetIssuanceSettingsByType, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlGetPackagesByPackageProduct(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetPackagesByPackageProduct, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlCheckMailNotificationSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertCheckMailNotificationSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlGetPkiAgentSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodMdmCertGetPkiAgentSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) MdmCertCtrlSetPkiAgentSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMdmCertSetPkiAgentSettings, serverEnsureMap(params))
}
