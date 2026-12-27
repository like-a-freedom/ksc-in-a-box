package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetRole(ctx context.Context, budget *Budget, roleID int, fields []string) (jsontext.Value, error) {
	req, err := BuildGetRole(roleID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodHstAccessGetRole, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteRole(ctx context.Context, budget *Budget, roleID int, protection bool) error {
	req, err := BuildDeleteRole(roleID, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessDeleteRole, req)
}

func (c *Client) GetObjectAcl(ctx context.Context, budget *Budget, objID, objType int) (ObjectAcl, error) {
	req, err := BuildGetScObjectAcl(objID, objType)
	if err != nil {
		return ObjectAcl{}, err
	}
	var out ObjectAcl
	err = c.CallRaw(ctx, budget, MethodHstAccessGetScObjectAcl, req, func(body []byte) error {
		var derr error
		out, derr = DecodeObjectAcl(body)
		return derr
	})
	return out, err
}

func (c *Client) GetAccessibleFuncAreas(ctx context.Context, budget *Budget, groupID int, accessMask uint32, product, version string, invert bool) ([]string, error) {
	req, err := BuildGetAccessibleFuncAreas(groupID, accessMask, product, version, invert)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallRaw(ctx, budget, MethodHstAccessGetAccessibleFuncAreas, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAccessibleFuncAreas(body)
		return derr
	})
	return out, err
}

func (c *Client) ModifyScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := BuildModifyOrSetScObjectAcl(objID, objType, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessModifyScObjectAcl, req)
}

func (c *Client) ModifyScVServerAcl(ctx context.Context, budget *Budget, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := BuildModifyOrSetScVServerAcl(vserverID, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessModifyScVServerAcl, req)
}

func (c *Client) SetScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := BuildModifyOrSetScObjectAcl(objID, objType, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessSetScObjectAcl, req)
}

func (c *Client) SetScVServerAcl(ctx context.Context, budget *Budget, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := BuildModifyOrSetScVServerAcl(vserverID, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessSetScVServerAcl, req)
}

func (c *Client) GetScVServerAcl(ctx context.Context, budget *Budget, vserverID int) (ObjectAcl, error) {
	req, err := BuildGetScVServerAcl(vserverID)
	if err != nil {
		return ObjectAcl{}, err
	}
	var out ObjectAcl
	err = c.CallRaw(ctx, budget, MethodHstAccessGetScVServerAcl, req, func(body []byte) error {
		var derr error
		out, derr = DecodeObjectAcl(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, checkCurrentUserAce bool) error {
	req, err := BuildDeleteScObjectAcl(objID, objType, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessDeleteScObjectAcl, req)
}

func (c *Client) DeleteScVServerAcl(ctx context.Context, budget *Budget, vserverID int, checkCurrentUserAce bool) error {
	req, err := BuildDeleteScVServerAcl(vserverID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessDeleteScVServerAcl, req)
}

func (c *Client) GetVisualViewForAccessRights(ctx context.Context, budget *Budget, langCode string, objID, objType int) (jsontext.Value, error) {
	req, err := BuildGetVisualViewForAccessRights(langCode, objID, objType)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallRaw(ctx, budget, MethodHstAccessGetVisualView, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVisualView(body)
		return derr
	})
	return out, err
}

func (c *Client) AccessCheckToAdmGroup(ctx context.Context, budget *Budget, groupID int, accessMask uint32, funcArea, product, version string) (bool, error) {
	req, err := BuildAccessCheckToAdmGroup(groupID, accessMask, funcArea, product, version)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodHstAccessCheckToAdmGroup, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddRole(ctx context.Context, budget *Budget, roleData map[string]any) (int, error) {
	req, err := BuildAddRole(roleData)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodHstAccessAddRole, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateRole(ctx context.Context, budget *Budget, roleID int, roleData map[string]any, protection bool) error {
	req, err := BuildUpdateRole(roleID, roleData, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHstAccessUpdateRole, req)
}

func (c *Client) FindRoles(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (AccessorHandle, error) {
	req, err := BuildFindRoles(filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
	if err != nil {
		return AccessorHandle{}, err
	}
	var out AccessorHandle
	err = c.CallRaw(ctx, budget, MethodHstAccessFindRoles, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAccessorHandle(body)
		return derr
	})
	return out, err
}

func (c *Client) GetTrustee(ctx context.Context, budget *Budget, trusteeID int, fields []string) (jsontext.Value, error) {
	req, err := BuildGetTrustee(trusteeID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodHstAccessGetTrustee, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) FindTrustees(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (AccessorHandle, error) {
	req, err := BuildFindTrustees(filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
	if err != nil {
		return AccessorHandle{}, err
	}
	var out AccessorHandle
	err = c.CallRaw(ctx, budget, MethodHstAccessFindTrustees, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAccessorHandle(body)
		return derr
	})
	return out, err
}

func (c *Client) GetPolicyReadonlyNodes(ctx context.Context, budget *Budget, groupID int, product, version, sectionName string, policySection map[string]any) (jsontext.Value, error) {
	req, err := BuildGetPolicyReadonlyNodes(groupID, product, version, sectionName, policySection)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodHstAccessGetPolicyReadonlyNodes, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetSettingsReadonlyNodes(ctx context.Context, budget *Budget, groupID int, product, version, sectionName string, settingsSection map[string]any) (jsontext.Value, error) {
	req, err := BuildGetSettingsReadonlyNodes(groupID, product, version, sectionName, settingsSection)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodHstAccessGetSettingsReadonlyNodes, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IsTaskTypeReadonly(ctx context.Context, budget *Budget, groupID int, product, version, taskTypeName string) (bool, error) {
	req, err := BuildIsTaskTypeReadonly(groupID, product, version, taskTypeName)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodHstAccessIsTaskTypeReadonly, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) CheckEffectiveRights(ctx context.Context, budget *Budget, vserverID int, trusteeID int64, product, version string, accessRights map[string]any) (bool, error) {
	req, err := BuildCheckEffectiveRights(vserverID, trusteeID, product, version, accessRights)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodHstAccessCheckEffectiveRights, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFuncAreaMappingToPolicies(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, MethodHstAccessGetMapFuncAreaToPolicies, product, version)
}

func (c *Client) GetFuncAreaMappingToSettings(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, MethodHstAccessGetMapFuncAreaToSettings, product, version)
}

func (c *Client) GetFuncAreaMappingToTasks(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, MethodHstAccessGetMapFuncAreaToTasks, product, version)
}

func (c *Client) GetFuncAreaMappingToReports(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, MethodHstAccessGetMapFuncAreaToReports, product, version)
}

func (c *Client) GetFuncAreaMapping(ctx context.Context, budget *Budget, method string, product, version string) (jsontext.Value, error) {
	req, err := BuildFuncAreaMapping(product, version)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, method, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
