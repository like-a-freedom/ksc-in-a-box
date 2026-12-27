package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetTrafficRestrictions(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, MethodTrafficGetRestrictions, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeTrafficRestrictions(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteTrafficRestriction(ctx context.Context, budget *Budget, restrictionID int64) error {
	req, err := BuildTrafficDeleteRestrictionRequest(restrictionID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTrafficDeleteRestriction, req)
}

func (c *Client) AddTrafficRestriction(ctx context.Context, budget *Budget, restriction map[string]any) (int64, error) {
	req, err := BuildTrafficAddRestrictionRequest(restriction)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodTrafficAddRestriction, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateTrafficRestriction(ctx context.Context, budget *Budget, restrictionID int64, restriction map[string]any) error {
	req, err := BuildTrafficUpdateRestrictionRequest(restrictionID, restriction)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTrafficUpdateRestriction, req)
}
