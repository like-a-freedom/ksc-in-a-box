package kscapi

import "context"

func (c *Client) DeleteSecurityGroup(ctx context.Context, budget *Budget, grpID int, checkCurrentUserAce bool) error {
	req, err := BuildDeleteSecurityGroup(grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3DeleteSecurityGroup, req)
}

func (c *Client) AddSecurityGroup(ctx context.Context, budget *Budget, grpParams map[string]any, vserverID int) (int, error) {
	req, err := BuildAddSecurityGroup(grpParams, vserverID)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodSecPolicy3AddSecurityGroup, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateSecurityGroup(ctx context.Context, budget *Budget, grpID int, grpParams map[string]any) error {
	req, err := BuildUpdateSecurityGroup(grpID, grpParams)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3UpdateSecurityGroup, req)
}

func (c *Client) AddUserIntoSecurityGroup(ctx context.Context, budget *Budget, userID, grpID int, checkCurrentUserAce bool) error {
	req, err := BuildUserSecurityGroupOp(userID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3AddUserIntoSecurityGroup, req)
}

func (c *Client) DeleteUserFromSecurityGroup(ctx context.Context, budget *Budget, userID, grpID int, checkCurrentUserAce bool) error {
	req, err := BuildUserSecurityGroupOp(userID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3DeleteUserFromSecurityGroup, req)
}

func (c *Client) MoveUserIntoOtherSecurityGroup(ctx context.Context, budget *Budget, userID, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	req, err := BuildMoveUserSecurityGroup(userID, grpFrom, grpTo, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3MoveUserIntoOtherSecurityGroup, req)
}

func (c *Client) AddTrusteeIntoSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	req, err := BuildTrusteeSecurityGroupOp(trusteeID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3AddTrusteeIntoSecurityGroup, req)
}

func (c *Client) DeleteTrusteeFromSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	req, err := BuildTrusteeSecurityGroupOp(trusteeID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3DeleteTrusteeFromSecurityGroup, req)
}

func (c *Client) MoveTrusteeIntoOtherSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	req, err := BuildMoveTrusteeSecurityGroup(trusteeID, grpFrom, grpTo, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3MoveTrusteeIntoOtherSecGroup, req)
}

func (c *Client) CloseUserConnections(ctx context.Context, budget *Budget, userID int) error {
	req, err := BuildCloseUserConnections(userID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicy3CloseUserConnections, req)
}
