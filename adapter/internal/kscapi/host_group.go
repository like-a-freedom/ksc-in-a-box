package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
)

const (
	MethodGroupIdSuper                  = "/api/v1.0/HostGroup.GroupIdSuper"
	MethodGetGroupInfo                  = "/api/v1.0/HostGroup.GetGroupInfo"
	MethodGetSubgroups                  = "/api/v1.0/HostGroup.GetSubgroups"
	MethodGetGroupId                    = "/api/v1.0/HostGroup.GetGroupId"
	MethodMoveHostsFromGroupToGroup     = "/api/v1.0/HostGroup.MoveHostsFromGroupToGroup"
	MethodResolveAndMoveToGroup         = "/api/v1.0/HostGroup.ResolveAndMoveToGroup"
	MethodGetDomains                    = "/api/v1.0/HostGroup.GetDomains"
	MethodGetDomainHosts                = "/api/v1.0/HostGroup.GetDomainHosts"
	MethodAddDomain                     = "/api/v1.0/HostGroup.AddDomain"
	MethodDelDomain                     = "/api/v1.0/HostGroup.DelDomain"
	MethodRestartNetworkScanning        = "/api/v1.0/HostGroup.RestartNetworkScanning"
	MethodAddHost                       = "/api/v1.0/HostGroup.AddHost"
	MethodUpdateHostsMultiple           = "/api/v1.0/HostGroup.UpdateHostsMultiple"
	MethodRemoveHost                    = "/api/v1.0/HostGroup.RemoveHost"
	MethodFindHostsAsync                = "/api/v1.0/HostGroup.FindHostsAsync"
	MethodFindHostsAsyncCancel          = "/api/v1.0/HostGroup.FindHostsAsyncCancel"
	MethodFindHostsAsyncGetAccessor     = "/api/v1.0/HostGroup.FindHostsAsyncGetAccessor"
	MethodZeroVirusCountForGroup        = "/api/v1.0/HostGroup.ZeroVirusCountForGroup"
	MethodZeroVirusCountForHosts        = "/api/v1.0/HostGroup.ZeroVirusCountForHosts"
	MethodAddHostsForSync               = "/api/v1.0/HostGroup.AddHostsForSync"
	MethodAddGroupHostsForSync          = "/api/v1.0/HostGroup.AddGroupHostsForSync"
	MethodGetHostProducts               = "/api/v1.0/HostGroup.GetHostProducts"
	MethodHostGroupSSRead               = "/api/v1.0/HostGroup.SS_Read"
	MethodHostGroupSSWrite              = "/api/v1.0/HostGroup.SS_Write"
	MethodHostGroupSSCreateSection      = "/api/v1.0/HostGroup.SS_CreateSection"
	MethodHostGroupSSDeleteSection      = "/api/v1.0/HostGroup.SS_DeleteSection"
	MethodHostGroupSSGetNames           = "/api/v1.0/HostGroup.SS_GetNames"
	MethodGetRunTimeInfo                = "/api/v1.0/HostGroup.GetRunTimeInfo"
	MethodGetStaticInfo                 = "/api/v1.0/HostGroup.GetStaticInfo"
	MethodSetNextMode                   = "/api/v1.0/HostGroup.SetNextMode"
	MethodGetHostfixesForProductOnHost  = "/api/v1.0/HostGroup.GetHostfixesForProductOnHost"
	MethodGetAllHostfixes               = "/api/v1.0/HostGroup.GetAllHostfixes"
	MethodFindUsers                     = "/api/v1.0/HostGroup.FindUsers"
	MethodSetLocInfo                    = "/api/v1.0/HostGroup.SetLocInfo"
	MethodGetHostTasks                  = "/api/v1.0/HostGroup.GetHostTasks"
	MethodGetComponentsForProductOnHost = "/api/v1.0/HostGroup.GetComponentsForProductOnHost"
	MethodGetInstanceStatistics         = "/api/v1.0/HostGroup.GetInstanceStatistics"
)

func (c *Client) GroupIdSuper(ctx context.Context, budget *Budget) (int, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodGroupIdSuper, map[string]any{})
	if err != nil {
		return 0, err
	}
	n, err := DecodeIntRetVal(Envelope{PxgRetVal: v})
	return n, err
}

func (c *Client) GetGroupInfoNative(ctx context.Context, budget *Budget, groupID int) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetGroupInfo, map[string]any{"nGroupId": groupID})
}

func (c *Client) GetSubgroups(ctx context.Context, budget *Budget, groupID int) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetSubgroups, map[string]any{"nGroupId": groupID})
}

func (c *Client) GetGroupIdByName(ctx context.Context, budget *Budget, name string) (int, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodGetGroupId, map[string]any{"strName": name})
	if err != nil {
		return 0, err
	}
	return DecodeIntRetVal(Envelope{PxgRetVal: v})
}

func (c *Client) MoveHostsFromGroupToGroup(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodMoveHostsFromGroupToGroup, ensureMap(params))
}

func (c *Client) ResolveAndMoveToGroup(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodResolveAndMoveToGroup, ensureMap(params))
}

func (c *Client) GetDomains(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetDomains, map[string]any{})
}

func (c *Client) GetDomainHosts(ctx context.Context, budget *Budget, domain string) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetDomainHosts, map[string]any{"domain": domain})
}

func (c *Client) AddDomain(ctx context.Context, budget *Budget, domain string, domainType int) error {
	return c.CallAck(ctx, budget, MethodAddDomain, map[string]any{"domain": domain, "nType": domainType})
}

func (c *Client) DelDomain(ctx context.Context, budget *Budget, domain string) error {
	return c.CallAck(ctx, budget, MethodDelDomain, map[string]any{"domain": domain})
}

func (c *Client) RestartNetworkScanning(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, MethodRestartNetworkScanning, map[string]any{})
}

func (c *Client) AddHost(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodAddHost, params)
	if err != nil {
		return "", err
	}
	s, _, _, derr := decodeAttribute[string](v)
	if derr != nil {
		return "", derr
	}
	return s, nil
}

func (c *Client) UpdateHostsMultiple(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUpdateHostsMultiple, ensureMap(params))
}

func (c *Client) RemoveHost(ctx context.Context, budget *Budget, hostName string) error {
	return c.CallAck(ctx, budget, MethodRemoveHost, map[string]any{"wstrHostName": hostName})
}

func (c *Client) FindHostsAsync(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	v, err := c.callRawParams(ctx, budget, MethodFindHostsAsync, params)
	if err != nil {
		return "", err
	}
	// Async search returns strRequestId at top level.
	var wire struct {
		RequestID string `json:"strRequestId"`
	}
	if err := json.Unmarshal(v, &wire); err != nil || wire.RequestID == "" {
		return "", ErrMalformedResponse
	}
	return wire.RequestID, nil
}

// FindHostsAsyncGetAccessor exchanges a finished FindHostsAsync request ID
// for a ChunkAccessor over its host results.
func (c *Client) FindHostsAsyncGetAccessor(ctx context.Context, budget *Budget, requestID string) (string, error) {
	v, err := c.callRawParams(ctx, budget, MethodFindHostsAsyncGetAccessor, map[string]any{"wstrRequestId": requestID})
	if err != nil {
		return "", err
	}
	var wire struct {
		Accessor string `json:"strAccessor"`
	}
	if err := json.Unmarshal(v, &wire); err == nil && wire.Accessor != "" {
		return wire.Accessor, nil
	}
	var accessor string
	if err := json.Unmarshal(v, &accessor); err != nil || accessor == "" {
		return "", ErrMalformedResponse
	}
	return accessor, nil
}

func (c *Client) FindHostsAsyncCancel(ctx context.Context, budget *Budget, requestID string) error {
	return c.CallAck(ctx, budget, MethodFindHostsAsyncCancel, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) ZeroVirusCountForGroup(ctx context.Context, budget *Budget, groupID int) (string, error) {
	v, err := c.callRawParams(ctx, budget, MethodZeroVirusCountForGroup, map[string]any{"nGroupId": groupID})
	if err != nil {
		return "", err
	}
	var wire struct {
		GUID string `json:"strActionGuid"`
	}
	if err := json.Unmarshal(v, &wire); err != nil {
		return "", ErrMalformedResponse
	}
	return wire.GUID, nil
}

func (c *Client) ZeroVirusCountForHosts(ctx context.Context, budget *Budget, hostNames []string) (string, error) {
	v, err := c.callRawParams(ctx, budget, MethodZeroVirusCountForHosts, map[string]any{"vecHosts": hostNames})
	if err != nil {
		return "", err
	}
	var wire struct {
		GUID string `json:"strActionGuid"`
	}
	if err := json.Unmarshal(v, &wire); err != nil {
		return "", ErrMalformedResponse
	}
	return wire.GUID, nil
}

func (c *Client) AddHostsForSync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAddHostsForSync, ensureMap(params))
}

func (c *Client) AddGroupHostsForSync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAddGroupHostsForSync, ensureMap(params))
}

func (c *Client) GetHostProductsParams(ctx context.Context, budget *Budget, hostName string) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetHostProducts, map[string]any{"strHostName": hostName})
}

func (c *Client) HostGroupSSRead(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodHostGroupSSRead, params)
}

func (c *Client) HostGroupSSWrite(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSWrite, ensureMap(params))
}

func (c *Client) HostGroupSSCreateSection(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSCreateSection, ensureMap(params))
}

func (c *Client) HostGroupSSDeleteSection(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSDeleteSection, ensureMap(params))
}

func (c *Client) HostGroupSSGetNames(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodHostGroupSSGetNames, params)
}

func (c *Client) GetRunTimeInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetRunTimeInfo, params)
}

func (c *Client) GetStaticInfo(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetStaticInfo, map[string]any{})
}

func (c *Client) SetNextMode(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSetNextMode, ensureMap(params))
}

func (c *Client) GetHostfixesForProductOnHost(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetHostfixesForProductOnHost, params)
}

func (c *Client) GetAllHostfixes(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetAllHostfixes, map[string]any{})
}

func (c *Client) FindUsersParams(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callRawParams(ctx, budget, MethodFindUsers, params)
}

func (c *Client) SetLocInfo(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSetLocInfo, ensureMap(params))
}

func (c *Client) GetHostTasks(ctx context.Context, budget *Budget, hostName string) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetHostTasks, map[string]any{"strHostName": hostName})
}

func (c *Client) GetComponentsForProductOnHost(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetComponentsForProductOnHost, params)
}

func (c *Client) GetInstanceStatistics(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetInstanceStatistics, params)
}
