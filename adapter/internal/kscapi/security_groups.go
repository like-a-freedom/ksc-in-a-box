package kscapi

import (
	"fmt"
)

const (
	MethodSecPolicy3AddSecurityGroup               = "/api/v1.0/SecurityPolicy3.AddSecurityGroup"
	MethodSecPolicy3UpdateSecurityGroup            = "/api/v1.0/SecurityPolicy3.UpdateSecurityGroup"
	MethodSecPolicy3DeleteSecurityGroup            = "/api/v1.0/SecurityPolicy3.DeleteSecurityGroup"
	MethodSecPolicy3AddUserIntoSecurityGroup       = "/api/v1.0/SecurityPolicy3.AddUserIntoSecurityGroup"
	MethodSecPolicy3DeleteUserFromSecurityGroup    = "/api/v1.0/SecurityPolicy3.DeleteUserFromSecurityGroup"
	MethodSecPolicy3MoveUserIntoOtherSecurityGroup = "/api/v1.0/SecurityPolicy3.MoveUserIntoOtherSecurityGroup"
	MethodSecPolicy3AddTrusteeIntoSecurityGroup    = "/api/v1.0/SecurityPolicy3.AddTrusteeIntoSecurityGroup"
	MethodSecPolicy3DeleteTrusteeFromSecurityGroup = "/api/v1.0/SecurityPolicy3.DeleteTrusteeFromSecurityGroup"
	MethodSecPolicy3MoveTrusteeIntoOtherSecGroup   = "/api/v1.0/SecurityPolicy3.MoveTrusteeIntoOtherSecurityGroup"
	MethodSecPolicy3CloseUserConnections           = "/api/v1.0/SecurityPolicy3.CloseUserConnections"
)

func BuildAddSecurityGroup(grpParams map[string]any, vserverID int) (map[string]any, error) {
	if grpParams == nil {
		return nil, fmt.Errorf("%w: pGrpParams is required", errInvalidArg)
	}
	return map[string]any{"pGrpParams": grpParams, "lVsId": vserverID}, nil
}

func BuildUpdateSecurityGroup(grpID int, grpParams map[string]any) (map[string]any, error) {
	if grpID <= 0 {
		return nil, fmt.Errorf("%w: lGrpId must be positive", errInvalidArg)
	}
	if grpParams == nil {
		return nil, fmt.Errorf("%w: pGrpParams is required", errInvalidArg)
	}
	return map[string]any{"lGrpId": grpID, "pGrpParams": grpParams}, nil
}

func BuildDeleteSecurityGroup(grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if grpID <= 0 {
		return nil, fmt.Errorf("%w: lGrpId must be positive", errInvalidArg)
	}
	return map[string]any{"lGrpId": grpID, "bCheckCurrentUserAce": checkCurrentUserAce}, nil
}

func BuildUserSecurityGroupOp(userID, grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if userID <= 0 || grpID <= 0 {
		return nil, fmt.Errorf("%w: lUserId and lGrpId must be positive", errInvalidArg)
	}
	return map[string]any{
		"lUserId":              userID,
		"lGrpId":               grpID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildMoveUserSecurityGroup(userID, grpFrom, grpTo int, checkCurrentUserAce bool) (map[string]any, error) {
	if userID <= 0 || grpFrom <= 0 || grpTo <= 0 {
		return nil, fmt.Errorf("%w: lUserId, lGrpIdFrom, and lGrpIdTo must be positive", errInvalidArg)
	}
	return map[string]any{
		"lUserId":              userID,
		"lGrpIdFrom":           grpFrom,
		"lGrpIdTo":             grpTo,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildCloseUserConnections(userID int) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", errInvalidArg)
	}
	return map[string]any{"lUserId": userID}, nil
}
