package kscapi

import (
	"context"
)

func (c *Client) ListHostMoveRules(ctx context.Context, budget *Budget, fields []string) ([]HostMoveRule, error) {
	if len(fields) == 0 {
		fields = DefaultHostMoveRuleFields
	}
	req, err := BuildHostMoveGetRulesRequest(fields)
	if err != nil {
		return nil, err
	}
	var out []HostMoveRule
	err = c.CallEnvelope(ctx, budget, MethodHostMoveGetRules, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostMoveRules(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostMoveRule(ctx context.Context, budget *Budget, ruleID int) (HostMoveRule, error) {
	req, err := BuildHostMoveGetRuleRequest(ruleID)
	if err != nil {
		return HostMoveRule{}, err
	}
	var out HostMoveRule
	err = c.CallEnvelope(ctx, budget, MethodHostMoveGetRule, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostMoveRule(env)
		return derr
	})
	return out, err
}

func (c *Client) AddHostMoveRule(ctx context.Context, budget *Budget, in HostMoveRuleInput) (int, error) {
	req, err := BuildHostMoveAddRuleRequest(in)
	if err != nil {
		return 0, err
	}
	var id int
	err = c.CallEnvelope(ctx, budget, MethodHostMoveAddRule, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeIntRetVal(env)
		return derr
	})
	return id, err
}

func (c *Client) DeleteHostMoveRule(ctx context.Context, budget *Budget, ruleID int) error {
	req, err := BuildHostMoveDeleteRuleRequest(ruleID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveDeleteRule, req)
}

func (c *Client) ExecuteHostMoveRulesNow(ctx context.Context, budget *Budget, groupID int, ruleIDs []int, options int) (string, error) {
	req, err := BuildHostMoveExecuteRulesNowRequest(groupID, ruleIDs, options)
	if err != nil {
		return "", err
	}
	var guid string
	err = c.CallEnvelope(ctx, budget, MethodHostMoveExecuteRulesNow, req, func(env Envelope) error {
		var derr error
		guid, derr = DecodeActionGUID(env)
		return derr
	})
	return guid, err
}

func (c *Client) UpdateHostMoveRule(ctx context.Context, budget *Budget, ruleID int, in HostMoveRuleInput) error {
	req, err := BuildHostMoveUpdateRuleRequest(ruleID, in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveUpdateRule, req)
}

func (c *Client) UpdateHostMoveRules(ctx context.Context, budget *Budget, rules []HostMoveRuleInput) error {
	req, err := BuildHostMoveUpdateRulesRequest(rules)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveUpdateRules, req)
}

func (c *Client) SetHostMoveRulesOrder(ctx context.Context, budget *Budget, ruleIDs []int) error {
	req, err := BuildHostMoveSetRulesOrderRequest(ruleIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveSetRulesOrder, req)
}
