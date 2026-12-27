package kscapi

import "context"

func (c *Client) GetKillChainByIDs(ctx context.Context, budget *Budget, hostID, elementID string) (KillChainResult, error) {
	req, err := BuildKillChainGetByIDsRequest(hostID, elementID)
	if err != nil {
		return KillChainResult{}, err
	}
	var out KillChainResult
	err = c.CallRaw(ctx, budget, MethodKillChainGetByIDs, req, func(body []byte) error {
		var derr error
		out, derr = DecodeKillChainResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) GetKillChainByIDs2(ctx context.Context, budget *Budget, hostID, productName, productVersion, elementID string) (KillChainResult, error) {
	req, err := BuildKillChainGetByIDs2Request(hostID, productName, productVersion, elementID)
	if err != nil {
		return KillChainResult{}, err
	}
	var out KillChainResult
	err = c.CallRaw(ctx, budget, MethodKillChainGetByIDs2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeKillChainResponse(body)
		return derr
	})
	return out, err
}
