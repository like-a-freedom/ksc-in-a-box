package kscapi

import (
	"context"
	"errors"
	"strings"
)

// ErrHostNotUnassigned is returned before dispatch when deletion is requested for
// a host that is still inside a Managed group.
var ErrHostNotUnassigned = errors.New("kscapi: device must be moved to Unassigned before deletion")

// MoveHostsToGroup moves one or more host names into targetGroupID.
func (c *Client) MoveHostsToGroup(ctx context.Context, budget *Budget, traceID [16]byte, targetGroupID int, hostNames []string) error {
	if targetGroupID < 0 || !validHostList(hostNames) {
		return transportErr(MethodMoveHostsToGroup, "validation", true, ErrMalformedResponse)
	}
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodMoveHostsToGroup,
		replayUnsafe: true,
		payload: map[string]any{
			"nGroup":     targetGroupID,
			"pHostNames": hostNames,
		},
	})
	return err
}

// UpdateHost updates writable attributes on a single host.
func (c *Client) UpdateHost(ctx context.Context, budget *Budget, traceID [16]byte, hostName string, info map[string]any) error {
	if strings.TrimSpace(hostName) == "" || len(info) == 0 {
		return transportErr(MethodUpdateHost, "validation", true, ErrMalformedResponse)
	}
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodUpdateHost,
		replayUnsafe: true,
		payload: map[string]any{
			"strHostName": hostName,
			"pInfo":       info,
		},
	})
	return err
}

// RemoveUnassignedHosts deletes hosts only when the caller has verified they are
// in the Unassigned group, preventing accidental escalation from Managed removal.
func (c *Client) RemoveUnassignedHosts(ctx context.Context, budget *Budget, traceID [16]byte, hostNames []string, confirmedUnassigned bool) error {
	if !validHostList(hostNames) {
		return transportErr(MethodRemoveHosts, "validation", true, ErrMalformedResponse)
	}
	if !confirmedUnassigned {
		return ErrHostNotUnassigned
	}
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodRemoveHosts,
		replayUnsafe: true,
		payload: map[string]any{
			"pHostNames": hostNames,
		},
	})
	return err
}

// SendWolSignal dispatches a Wake-on-LAN signal for one or more host names.
func (c *Client) SendWolSignal(ctx context.Context, budget *Budget, traceID [16]byte, hostNames []string) error {
	if !validHostList(hostNames) {
		return transportErr(MethodSendWolSignal, "validation", true, ErrMalformedResponse)
	}
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodSendWolSignal,
		replayUnsafe: true,
		payload: map[string]any{
			"vecHostNames": hostNames,
		},
	})
	return err
}

func validHostList(hosts []string) bool {
	if len(hosts) == 0 {
		return false
	}
	for _, h := range hosts {
		if strings.TrimSpace(h) == "" {
			return false
		}
	}
	return true
}
