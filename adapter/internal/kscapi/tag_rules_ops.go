package kscapi

import (
	"context"
)

func (c *Client) ListTagRules(ctx context.Context, budget *Budget, fields []string) ([]HostTagRule, error) {
	var out []HostTagRule
	err := c.CallEnvelope(ctx, budget, MethodTagRuleList, BuildTagRuleListRequest(fields), func(env Envelope) error {
		var derr error
		out, derr = DecodeHostTagRules(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetTagRule(ctx context.Context, budget *Budget, tagValue string) (HostTagRule, bool, error) {
	req, err := BuildTagRuleGetRequest(tagValue)
	if err != nil {
		return HostTagRule{}, false, err
	}
	var out HostTagRule
	var found bool
	err = c.CallEnvelope(ctx, budget, MethodTagRuleGet, req, func(env Envelope) error {
		var derr error
		out, found, derr = DecodeHostTagRule(env.PxgRetVal)
		return derr
	})
	return out, found, err
}

func (c *Client) UpdateTagRule(ctx context.Context, budget *Budget, in HostTagRuleInput) error {
	req, err := BuildTagRuleUpdateRequest(in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleUpdate, req)
}

func (c *Client) DeleteTagRule(ctx context.Context, budget *Budget, tagValue string) error {
	req, err := BuildTagRuleDeleteRequest(tagValue)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleDelete, req)
}

func (c *Client) ExecuteTagRule(ctx context.Context, budget *Budget, tagValue string) (string, error) {
	req, err := BuildTagRuleExecuteRequest(tagValue)
	if err != nil {
		return "", err
	}
	var guid string
	err = c.CallRaw(ctx, budget, MethodTagRuleExecute, req, func(body []byte) error {
		var derr error
		guid, derr = DecodeExecuteRuleActionGUID(body)
		return derr
	})
	return guid, err
}

func (c *Client) CancelTagRuleAction(ctx context.Context, budget *Budget, actionGUID string) error {
	req, err := BuildTagRuleCancelActionRequest(actionGUID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleCancelAction, req)
}
