package kscapi

import "context"

func (c *Client) CreateEventProcessing(ctx context.Context, budget *Budget, fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	req, err := BuildEventProcessingCreateRequest(fields, order, lifetimeSec, params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreate, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessing2(ctx context.Context, budget *Budget, filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (string, error) {
	req, err := BuildEventProcessingCreate2Request(filter, fields, order, lifetimeSec, params)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreate2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessingForHost(ctx context.Context, budget *Budget, hostName, product, version string, fields []string, order []EventOrderField, lifetimeSec int) (string, error) {
	req, err := BuildEventProcessingForHostRequest(hostName, product, version, fields, order, lifetimeSec)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreateForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CreateEventProcessingForHost2(ctx context.Context, budget *Budget, hostName, product, version string, filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int) (string, error) {
	req, err := BuildEventProcessingForHost2Request(hostName, product, version, filter, fields, order, lifetimeSec)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodEventProcCreateForHost2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeEventIteratorResponse(body)
		return derr
	})
	return out, err
}
