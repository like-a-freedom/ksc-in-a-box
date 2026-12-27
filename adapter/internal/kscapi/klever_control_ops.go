package kscapi

import "context"

func (c *Client) DownloadDistributiveAsync(ctx context.Context, budget *Budget, distribLocID int, extendedSettings map[string]any) (string, error) {
	req, err := BuildDownloadDistributiveAsyncRequest(distribLocID, extendedSettings)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodKLEVerDownloadDistributiveAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelDownloadDistributive(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildCancelDownloadDistributiveRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodKLEVerCancelDownloadDistributive, req)
}

func (c *Client) GetDownloadDistributiveResult(ctx context.Context, budget *Budget, requestID string) (string, error) {
	req, err := BuildCancelDownloadDistributiveRequest(requestID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodKLEVerGetDownloadDistributiveResult, req, func(body []byte) error {
		var derr error
		out, derr = DecodeDownloadDistributiveResult(body)
		return derr
	})
	return out, err
}

func (c *Client) ChangeCreatePackage(ctx context.Context, budget *Budget, toCreate, notToCreate []int64, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodKLEVerChangeCreatePackage, BuildChangeCreatePackageRequest(toCreate, notToCreate, params))
}
