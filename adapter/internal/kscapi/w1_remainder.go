package kscapi

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
)

// KSC OpenAPI v1.0 method paths for remaining W1 HostGroup/HWInv/Inventory methods.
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

	MethodHWInvAddObject          = "/api/v1.0/HWInvStorage.AddHWInvObject"
	MethodHWInvSetObject          = "/api/v1.0/HWInvStorage.SetHWInvObject"
	MethodHWInvDelObject          = "/api/v1.0/HWInvStorage.DelHWInvObject"
	MethodHWInvSetWriteOffFlag    = "/api/v1.0/HWInvStorage.SetWriteOffFlag"
	MethodHWInvSetProcessingRules = "/api/v1.0/HWInvStorage.SetProcessingRules"
	MethodHWInvImport             = "/api/v1.0/HWInvStorage.ImportHWInvStorage2"
	MethodHWInvImportCancel       = "/api/v1.0/HWInvStorage.ImportHWInvStorageCancel"
	MethodHWInvDelObject2         = "/api/v1.0/HWInvStorage.DelHWInvObject2"
	MethodHWInvSetCorpFlag2       = "/api/v1.0/HWInvStorage.SetCorpFlag2"
	MethodHWInvSetWriteOffFlag2   = "/api/v1.0/HWInvStorage.SetWriteOffFlag2"
	MethodHWInvAddDynColumn       = "/api/v1.0/HWInvStorage.AddDynColumn"
	MethodHWInvDelDynColumn       = "/api/v1.0/HWInvStorage.DelDynColumn"

	MethodInvSetObservedApps       = "/api/v1.0/InventoryApi.SetObservedApps"
	MethodInvDeleteUninstalledApps = "/api/v1.0/InventoryApi.DeleteUninstalledApps"
)

func w1RemainderMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		MethodGroupIdSuper:                  {},
		MethodGetGroupInfo:                  {},
		MethodGetSubgroups:                  {allowNull: true},
		MethodGetGroupId:                    {},
		MethodMoveHostsFromGroupToGroup:     {replayUnsafe: true, ackOnly: true},
		MethodResolveAndMoveToGroup:         {replayUnsafe: true, ackOnly: true},
		MethodGetDomains:                    {},
		MethodGetDomainHosts:                {},
		MethodAddDomain:                     {replayUnsafe: true, ackOnly: true},
		MethodDelDomain:                     {replayUnsafe: true, ackOnly: true},
		MethodRestartNetworkScanning:        {replayUnsafe: true, ackOnly: true},
		MethodAddHost:                       {replayUnsafe: true},
		MethodUpdateHostsMultiple:           {replayUnsafe: true, ackOnly: true},
		MethodRemoveHost:                    {replayUnsafe: true, ackOnly: true},
		MethodFindHostsAsync:                {replayUnsafe: true, rawDecode: true},
		MethodFindHostsAsyncCancel:          {replayUnsafe: true, ackOnly: true},
		MethodFindHostsAsyncGetAccessor:     {replayUnsafe: true, rawDecode: true},
		MethodZeroVirusCountForGroup:        {replayUnsafe: true, rawDecode: true},
		MethodZeroVirusCountForHosts:        {replayUnsafe: true, rawDecode: true},
		MethodAddHostsForSync:               {replayUnsafe: true, ackOnly: true},
		MethodAddGroupHostsForSync:          {replayUnsafe: true, ackOnly: true},
		MethodGetHostProducts:               {},
		MethodHostGroupSSRead:               {replayUnsafe: true},
		MethodHostGroupSSWrite:              {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSCreateSection:      {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSDeleteSection:      {replayUnsafe: true, ackOnly: true},
		MethodHostGroupSSGetNames:           {replayUnsafe: true},
		MethodGetRunTimeInfo:                {},
		MethodGetStaticInfo:                 {},
		MethodSetNextMode:                   {replayUnsafe: true, ackOnly: true},
		MethodGetHostfixesForProductOnHost:  {},
		MethodGetAllHostfixes:               {},
		MethodFindUsers:                     {replayUnsafe: true, rawDecode: true},
		MethodSetLocInfo:                    {replayUnsafe: true, ackOnly: true},
		MethodGetHostTasks:                  {},
		MethodGetComponentsForProductOnHost: {},
		MethodGetInstanceStatistics:         {},
		MethodHWInvAddObject:                {replayUnsafe: true},
		MethodHWInvSetObject:                {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelObject:                {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetWriteOffFlag:          {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetProcessingRules:       {replayUnsafe: true, ackOnly: true},
		MethodHWInvImport:                   {replayUnsafe: true},
		MethodHWInvImportCancel:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelObject2:               {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetCorpFlag2:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvSetWriteOffFlag2:         {replayUnsafe: true, ackOnly: true},
		MethodHWInvAddDynColumn:             {replayUnsafe: true, ackOnly: true},
		MethodHWInvDelDynColumn:             {replayUnsafe: true, ackOnly: true},
		MethodInvSetObservedApps:            {replayUnsafe: true, ackOnly: true},
		MethodInvDeleteUninstalledApps:      {replayUnsafe: true, ackOnly: true},
		MethodExportHWInvStorage2:           {replayUnsafe: true},
		MethodExportHWInvStorageCancel:      {replayUnsafe: true, ackOnly: true},
		MethodAdHostsGetChildComputer:       {},
	}
}

func w1EnsureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (c *Client) callEnvelopeParams(ctx context.Context, budget *Budget, method string, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, method, w1EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) callRawParams(ctx context.Context, budget *Budget, method string, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, method, w1EnsureMap(params), func(body []byte) error {
		if len(body) == 0 {
			return ErrMalformedResponse
		}
		out = jsontext.Value(body)
		return nil
	})
	return out, err
}

// HostGroup remainder ops (generic params maps; wire keys verified/documented).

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
	return c.CallAck(ctx, budget, MethodMoveHostsFromGroupToGroup, w1EnsureMap(params))
}

func (c *Client) ResolveAndMoveToGroup(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodResolveAndMoveToGroup, w1EnsureMap(params))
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
	return c.CallAck(ctx, budget, MethodUpdateHostsMultiple, w1EnsureMap(params))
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
	return c.CallAck(ctx, budget, MethodAddHostsForSync, w1EnsureMap(params))
}

func (c *Client) AddGroupHostsForSync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAddGroupHostsForSync, w1EnsureMap(params))
}

func (c *Client) GetHostProductsParams(ctx context.Context, budget *Budget, hostName string) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodGetHostProducts, map[string]any{"strHostName": hostName})
}

func (c *Client) HostGroupSSRead(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	return c.callEnvelopeParams(ctx, budget, MethodHostGroupSSRead, params)
}

func (c *Client) HostGroupSSWrite(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSWrite, w1EnsureMap(params))
}

func (c *Client) HostGroupSSCreateSection(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSCreateSection, w1EnsureMap(params))
}

func (c *Client) HostGroupSSDeleteSection(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHostGroupSSDeleteSection, w1EnsureMap(params))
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
	return c.CallAck(ctx, budget, MethodSetNextMode, w1EnsureMap(params))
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
	return c.CallAck(ctx, budget, MethodSetLocInfo, w1EnsureMap(params))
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

// HWInvStorage remainder ops.

func (c *Client) AddHWInvObject(ctx context.Context, budget *Budget, params map[string]any) (int, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodHWInvAddObject, params)
	if err != nil {
		return 0, err
	}
	return DecodeIntRetVal(Envelope{PxgRetVal: v})
}

func (c *Client) SetHWInvObject(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHWInvSetObject, w1EnsureMap(params))
}

func (c *Client) DelHWInvObject(ctx context.Context, budget *Budget, objID int) error {
	return c.CallAck(ctx, budget, MethodHWInvDelObject, map[string]any{"nObjId": objID})
}

func (c *Client) SetHWInvWriteOffFlag(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetWriteOffFlag, map[string]any{"nObjId": objID, "bWriteOff": flag})
}

func (c *Client) SetHWInvProcessingRules(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodHWInvSetProcessingRules, w1EnsureMap(params))
}

func (c *Client) ImportHWInvStorage(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	v, err := c.callEnvelopeParams(ctx, budget, MethodHWInvImport, params)
	if err != nil {
		return "", err
	}
	s, _, _, derr := decodeAttribute[string](v)
	if derr != nil {
		return "", derr
	}
	return s, nil
}

func (c *Client) ImportHWInvStorageCancel(ctx context.Context, budget *Budget, requestID string) error {
	return c.CallAck(ctx, budget, MethodHWInvImportCancel, map[string]any{"wstrAsyncId": requestID})
}

func (c *Client) DelHWInvObject2(ctx context.Context, budget *Budget, objIDs []int) error {
	return c.CallAck(ctx, budget, MethodHWInvDelObject2, map[string]any{"vecObjIds": objIDs})
}

func (c *Client) SetHWInvCorpFlag2(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetCorpFlag2, map[string]any{"nObjId": objID, "bCorp": flag})
}

func (c *Client) SetHWInvWriteOffFlag2(ctx context.Context, budget *Budget, objID int, flag bool) error {
	return c.CallAck(ctx, budget, MethodHWInvSetWriteOffFlag2, map[string]any{"nObjId": objID, "bWriteOff": flag})
}

func (c *Client) AddHWInvDynColumn(ctx context.Context, budget *Budget, name string) error {
	return c.CallAck(ctx, budget, MethodHWInvAddDynColumn, map[string]any{"wstrDynColName": name})
}

func (c *Client) DelHWInvDynColumn(ctx context.Context, budget *Budget, columnID string) error {
	return c.CallAck(ctx, budget, MethodHWInvDelDynColumn, map[string]any{"wstrDynColId": columnID})
}

func (c *Client) ExportHWInvStorage2(ctx context.Context, budget *Budget, exportType HWInvExportType) (string, error) {
	req, err := BuildExportHWInvStorage2Request(exportType)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodExportHWInvStorage2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeExportHWInvStorage2Response(env)
		return derr
	})
	return out, err
}

func (c *Client) ExportHWInvStorageGetData(ctx context.Context, budget *Budget, asyncID string, maxBytes int) (HWInvExportChunk, error) {
	req, err := BuildExportHWInvStorageGetDataRequest(asyncID, maxBytes)
	if err != nil {
		return HWInvExportChunk{}, err
	}
	var out HWInvExportChunk
	err = c.CallRaw(ctx, budget, MethodExportHWInvStorageGetData, req, func(body []byte) error {
		var derr error
		out, derr = DecodeExportHWInvStorageGetDataResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ExportHWInvStorageCancel(ctx context.Context, budget *Budget, asyncID string) error {
	return c.CallAck(ctx, budget, MethodExportHWInvStorageCancel, map[string]any{"wstrAsyncId": asyncID})
}

func (c *Client) SetObservedApps(ctx context.Context, budget *Budget, apps []string) error {
	return c.CallAck(ctx, budget, MethodInvSetObservedApps, map[string]any{"vecObservedApps": apps})
}

func (c *Client) DeleteUninstalledApps(ctx context.Context, budget *Budget, apps []string) error {
	return c.CallAck(ctx, budget, MethodInvDeleteUninstalledApps, map[string]any{"vecApps": apps})
}

// GetAdChildComputerNative reads one AD computer by host ID (AdHosts.GetChildComputer).
func (c *Client) GetAdChildComputerNative(ctx context.Context, budget *Budget, idAdHost int, fields []string) (AdComputer, error) {
	if len(fields) == 0 {
		fields = DefaultAdChildOUFields
	}
	req, err := BuildAdHostsGetChildComputerRequest(idAdHost, fields)
	if err != nil {
		return AdComputer{}, err
	}
	var out AdComputer
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetChildComputer, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdComputer(env)
		return derr
	})
	return out, err
}
