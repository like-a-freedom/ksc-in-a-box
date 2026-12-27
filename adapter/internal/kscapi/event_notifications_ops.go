package kscapi

import "context"

func (c *Client) GetNotificationDefaultSettings(ctx context.Context, budget *Budget) (NotificationSettings, error) {
	var out NotificationSettings
	err := c.CallEnvelope(ctx, budget, MethodEventNotifGetDefaultSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeNotificationSettingsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetNotificationLimits(ctx context.Context, budget *Budget) (NotificationLimits, error) {
	var out NotificationLimits
	err := c.CallEnvelope(ctx, budget, MethodEventNotifGetNotificationLimits, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeNotificationLimitsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) SetNotificationDefaultSettings(ctx context.Context, budget *Budget, settings map[string]any) error {
	req, err := BuildEventNotificationSetSettingsRequest(settings)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifSetDefaultSettings, req)
}

func (c *Client) TestNotification(ctx context.Context, budget *Budget, notifType int, settings map[string]any) error {
	req, err := BuildEventNotificationTestRequest(notifType, settings)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifTestNotification, req)
}

func (c *Client) SetNotificationLimits(ctx context.Context, budget *Budget, limits map[string]any) error {
	req, err := BuildSiemSettingsRequest(limits)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodEventNotifSetNotificationLimits, req)
}
