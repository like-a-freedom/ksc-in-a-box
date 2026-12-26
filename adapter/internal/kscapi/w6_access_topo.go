package kscapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

// KSC OpenAPI v1.0 method paths for W6: Access control and Server topology
// (92 methods total across 12 classes).
// Every constant was verified present via Limits.IsMethodPresent on KSC Linux 17.0.0.3992.
const (
	// HstAccessControl (26)
	W6MethodHstAccessModifyScObjectAcl        = "/api/v1.0/HstAccessControl.ModifyScObjectAcl"
	W6MethodHstAccessModifyScVServerAcl       = "/api/v1.0/HstAccessControl.ModifyScVServerAcl"
	W6MethodHstAccessSetScObjectAcl           = "/api/v1.0/HstAccessControl.SetScObjectAcl"
	W6MethodHstAccessSetScVServerAcl          = "/api/v1.0/HstAccessControl.SetScVServerAcl"
	W6MethodHstAccessGetScObjectAcl           = "/api/v1.0/HstAccessControl.GetScObjectAcl"
	W6MethodHstAccessGetScVServerAcl          = "/api/v1.0/HstAccessControl.GetScVServerAcl"
	W6MethodHstAccessDeleteScObjectAcl        = "/api/v1.0/HstAccessControl.DeleteScObjectAcl"
	W6MethodHstAccessDeleteScVServerAcl       = "/api/v1.0/HstAccessControl.DeleteScVServerAcl"
	W6MethodHstAccessGetVisualView            = "/api/v1.0/HstAccessControl.GetVisualViewForAccessRights"
	W6MethodHstAccessCheckToAdmGroup          = "/api/v1.0/HstAccessControl.AccessCheckToAdmGroup"
	W6MethodHstAccessGetAccessibleFuncAreas   = "/api/v1.0/HstAccessControl.GetAccessibleFuncAreas"
	W6MethodHstAccessGetMapFuncAreaToPolicies = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToPolicies"
	W6MethodHstAccessGetMapFuncAreaToSettings = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToSettings"
	W6MethodHstAccessGetMapFuncAreaToTasks    = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToTasks"
	W6MethodHstAccessGetMapFuncAreaToReports  = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToReports"
	W6MethodHstAccessAddRole                  = "/api/v1.0/HstAccessControl.AddRole"
	W6MethodHstAccessUpdateRole               = "/api/v1.0/HstAccessControl.UpdateRole"
	W6MethodHstAccessDeleteRole               = "/api/v1.0/HstAccessControl.DeleteRole"
	W6MethodHstAccessGetRole                  = "/api/v1.0/HstAccessControl.GetRole"
	W6MethodHstAccessFindRoles                = "/api/v1.0/HstAccessControl.FindRoles"
	W6MethodHstAccessGetTrustee               = "/api/v1.0/HstAccessControl.GetTrustee"
	W6MethodHstAccessFindTrustees             = "/api/v1.0/HstAccessControl.FindTrustees"
	W6MethodHstAccessGetPolicyReadonlyNodes   = "/api/v1.0/HstAccessControl.GetPolicyReadonlyNodes"
	W6MethodHstAccessGetSettingsReadonlyNodes = "/api/v1.0/HstAccessControl.GetSettingsReadonlyNodes"
	W6MethodHstAccessIsTaskTypeReadonly       = "/api/v1.0/HstAccessControl.IsTaskTypeReadonly"
	W6MethodHstAccessCheckEffectiveRights     = "/api/v1.0/HstAccessControl.CheckEffectiveRights"

	// SecurityPolicy (14)
	W6MethodSecPolicyAddUser                     = "/api/v1.0/SecurityPolicy.AddUser"
	W6MethodSecPolicyDeleteUser                  = "/api/v1.0/SecurityPolicy.DeleteUser"
	W6MethodSecPolicyUpdateUser                  = "/api/v1.0/SecurityPolicy.UpdateUser"
	W6MethodSecPolicyGetUsers                    = "/api/v1.0/SecurityPolicy.GetUsers"
	W6MethodSecPolicyChangeUserPassword          = "/api/v1.0/SecurityPolicy.ChangeUserPassword"
	W6MethodSecPolicyGetCurrentUserId            = "/api/v1.0/SecurityPolicy.GetCurrentUserId"
	W6MethodSecPolicyGetCurrentUserTrusteeId     = "/api/v1.0/SecurityPolicy.GetCurrentUserTrusteeId"
	W6MethodSecPolicyGetCurrentUserId2           = "/api/v1.0/SecurityPolicy.GetCurrentUserId2"
	W6MethodSecPolicyUpdateTrustee               = "/api/v1.0/SecurityPolicy.UpdateTrustee"
	W6MethodSecPolicySavePerUserData             = "/api/v1.0/SecurityPolicy.SavePerUserData"
	W6MethodSecPolicyLoadPerUserData             = "/api/v1.0/SecurityPolicy.LoadPerUserData"
	W6MethodSecPolicySavePerUserData2            = "/api/v1.0/SecurityPolicy.SavePerUserData2"
	W6MethodSecPolicyLoadPerUserData2            = "/api/v1.0/SecurityPolicy.LoadPerUserData2"
	W6MethodSecPolicyIsCurrentUserPassExpiration = "/api/v1.0/SecurityPolicy.IsCurrentUserPassExpiration"

	// SecurityPolicy3 (10)
	W6MethodSecPolicy3AddSecurityGroup               = "/api/v1.0/SecurityPolicy3.AddSecurityGroup"
	W6MethodSecPolicy3UpdateSecurityGroup            = "/api/v1.0/SecurityPolicy3.UpdateSecurityGroup"
	W6MethodSecPolicy3DeleteSecurityGroup            = "/api/v1.0/SecurityPolicy3.DeleteSecurityGroup"
	W6MethodSecPolicy3AddUserIntoSecurityGroup       = "/api/v1.0/SecurityPolicy3.AddUserIntoSecurityGroup"
	W6MethodSecPolicy3DeleteUserFromSecurityGroup    = "/api/v1.0/SecurityPolicy3.DeleteUserFromSecurityGroup"
	W6MethodSecPolicy3MoveUserIntoOtherSecurityGroup = "/api/v1.0/SecurityPolicy3.MoveUserIntoOtherSecurityGroup"
	W6MethodSecPolicy3AddTrusteeIntoSecurityGroup    = "/api/v1.0/SecurityPolicy3.AddTrusteeIntoSecurityGroup"
	W6MethodSecPolicy3DeleteTrusteeFromSecurityGroup = "/api/v1.0/SecurityPolicy3.DeleteTrusteeFromSecurityGroup"
	W6MethodSecPolicy3MoveTrusteeIntoOtherSecGroup   = "/api/v1.0/SecurityPolicy3.MoveTrusteeIntoOtherSecurityGroup"
	W6MethodSecPolicy3CloseUserConnections           = "/api/v1.0/SecurityPolicy3.CloseUserConnections"

	// TotpGlobalSettings (5)
	W6MethodTotpGlobalSet2FaRequiredForAll = "/api/v1.0/TotpGlobalSettings.Set2FaRequiredForAll"
	W6MethodTotpGlobalGet2FaRequiredForAll = "/api/v1.0/TotpGlobalSettings.Get2FaRequiredForAll"
	W6MethodTotpGlobalSetSettings          = "/api/v1.0/TotpGlobalSettings.SetTotpGlobalSettings"
	W6MethodTotpGlobalGetSettings          = "/api/v1.0/TotpGlobalSettings.GetTotpGlobalSettings"
	W6MethodTotpGlobalIfCanConfigure2Fa    = "/api/v1.0/TotpGlobalSettings.IfCanConfigure2FaSettings"

	// TotpUserSettings (7)
	// Note: AddUserToTotpRequrementExceptions carries a vendor typo (missing "i").
	W6MethodTotpUserClearSecret              = "/api/v1.0/TotpUserSettings.ClearUserSecret"
	W6MethodTotpUserIfCanClear2FaSecret      = "/api/v1.0/TotpUserSettings.IfCanClearUser2FaSecret"
	W6MethodTotpUserAddToTotpRequrementExcep = "/api/v1.0/TotpUserSettings.AddUserToTotpRequrementExceptions"
	W6MethodTotpUserIfEnabled2FaForUser      = "/api/v1.0/TotpUserSettings.IfEnabled2FaForUser"
	W6MethodTotpUserCheck2FaForUser          = "/api/v1.0/TotpUserSettings.Check2FaForUser"
	W6MethodTotpUserAddToSetupAllowedList    = "/api/v1.0/TotpUserSettings.AddUserToSetupAllowedList"
	W6MethodTotpUserClearSecret2             = "/api/v1.0/TotpUserSettings.ClearUserSecret2"

	// CgwHelper (3)
	W6MethodCgwGetSlaveServerLocation   = "/api/v1.0/CgwHelper.GetSlaveServerLocation"
	W6MethodCgwGetSlaveServerVsLocation = "/api/v1.0/CgwHelper.GetSlaveServerVsLocation"
	W6MethodCgwGetNagentLocation        = "/api/v1.0/CgwHelper.GetNagentLocation"

	// GatewayConnection (5)
	W6MethodGwPrepareConnection            = "/api/v1.0/GatewayConnection.PrepareGatewayConnection"
	W6MethodGwPrepareToSecondaryServer     = "/api/v1.0/GatewayConnection.PrepareGatewayConnectionToSecondaryServer"
	W6MethodGwPrepareTunnelConnection      = "/api/v1.0/GatewayConnection.PrepareTunnelConnection"
	W6MethodGwPrepareHybridToSecondaryPort = "/api/v1.0/GatewayConnection.PrepareHybridGatewayConnectionToSecondaryServerPort"
	W6MethodGwCloseHybridToSecondaryPort   = "/api/v1.0/GatewayConnection.CloseHybridGatewayConnectionToSecondaryServerPort"

	// GroupSync (3)
	W6MethodGroupSyncGetInfo         = "/api/v1.0/GroupSync.GetSyncInfo"
	W6MethodGroupSyncGetHostsInfo    = "/api/v1.0/GroupSync.GetSyncHostsInfo"
	W6MethodGroupSyncGetDeliveryTime = "/api/v1.0/GroupSync.GetSyncDeliveryTime"

	// GroupSyncIterator (2)
	W6MethodGroupSyncIterGetNextItems = "/api/v1.0/GroupSyncIterator.GetNextItems"
	W6MethodGroupSyncIterRelease      = "/api/v1.0/GroupSyncIterator.ReleaseIterator"

	// ServerHierarchy (6)
	W6MethodSrvHierGetChildServers  = "/api/v1.0/ServerHierarchy.GetChildServers"
	W6MethodSrvHierGetServerInfo    = "/api/v1.0/ServerHierarchy.GetServerInfo"
	W6MethodSrvHierRegisterServer   = "/api/v1.0/ServerHierarchy.RegisterServer"
	W6MethodSrvHierDelServer        = "/api/v1.0/ServerHierarchy.DelServer"
	W6MethodSrvHierUpdateServer     = "/api/v1.0/ServerHierarchy.UpdateServer"
	W6MethodSrvHierFindSlaveServers = "/api/v1.0/ServerHierarchy.FindSlaveServers"

	// VServers (9)
	W6MethodVServersGetVServers        = "/api/v1.0/VServers.GetVServers"
	W6MethodVServersGetVServerInfo     = "/api/v1.0/VServers.GetVServerInfo"
	W6MethodVServersAddVServerInfo     = "/api/v1.0/VServers.AddVServerInfo"
	W6MethodVServersUpdateVServerInfo  = "/api/v1.0/VServers.UpdateVServerInfo"
	W6MethodVServersDelVServer         = "/api/v1.0/VServers.DelVServer"
	W6MethodVServersMoveVServer        = "/api/v1.0/VServers.MoveVServer"
	W6MethodVServersSetPermissions     = "/api/v1.0/VServers.SetPermissions"
	W6MethodVServersGetPermissions     = "/api/v1.0/VServers.GetPermissions"
	W6MethodVServersRecallCertAndClose = "/api/v1.0/VServers.RecallCertAndCloseConnections"

	// VServers2 (2)
	W6MethodVServers2GetStatistic  = "/api/v1.0/VServers2.GetVServerStatistic"
	W6MethodVServers2GetStatistic2 = "/api/v1.0/VServers2.GetVServerStatistic2"
)

// Attribute names verified on KSC Linux 17.0.0.3992.
const (
	W6AttrUserID              = "KLSPL_USER_ID"
	W6AttrUserName            = "KLSPL_USER_NAME"
	W6AttrUserFullName        = "KLSPL_USER_FULL_NAME"
	W6AttrUserDescription     = "KLSPL_USER_DESCRIPTION"
	W6AttrUserMail            = "KLSPL_USER_MAIL"
	W6AttrUserPhone           = "KLSPL_USER_PHONE"
	W6AttrUserEnabled         = "KLSPL_USER_ENABLED"
	W6AttrUserService         = "KLSPL_USER_SERVICE"
	W6AttrUserUIS             = "KLSPL_USER_UIS"
	W6AttrUserPwdForceChange  = "KLSPL_USER_PWD_FORCE_CHANGE"
	W6AttrUserPwdStartTime    = "KLSPL_USER_PWD_START_TIME"
	W6AttrUserRequestPassword = "KLSPL_USER_REQUEST_PASSWORD"

	W6AttrTotpIssuer             = "TotpIssuer"
	W6AttrTotpForbidConfigureMFA = "TotpForbidConfigureMFA"

	W6AttrVServerAgents    = "KLVSRV_AGENTS"
	W6AttrVServerCreated   = "KLVSRV_CREATED"
	W6AttrVServerGroups    = "KLVSRV_GROUPS"
	W6AttrVServerHosts     = "KLVSRV_HOSTS"
	W6AttrVServerLicenses  = "KLVSRV_LICENSES"
	W6AttrVServerMDMiOS    = "KLVSRV_MDMIOS"
	W6AttrVServerMobiles   = "KLVSRV_MOBILIES" // Vendor spelling verified live.
	W6AttrVServerProducts  = "KLVSRV_PRODUCTS"
	W6AttrVServerProducts2 = "KLVSRV_PRODUCTS_2"
	W6AttrVServerUsers     = "KLVSRV_USERS"

	// Vendor typo observed in HstAccessControl.GetVisualViewForAccessRights.
	W6FuncAreaGeneralLive = "FUNC_AREA_GERENAL"
)

var (
	w6ErrInvalidArg = errors.New("kscapi: invalid W6 argument")
	w6Redacted      = "[REDACTED]"
)

// w6AccessTopoMethodPolicies returns the transport allowlist policies for all 92 W6 methods.
func w6AccessTopoMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// HstAccessControl (26)
		W6MethodHstAccessModifyScObjectAcl:        {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessModifyScVServerAcl:       {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessSetScObjectAcl:           {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessSetScVServerAcl:          {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessGetScObjectAcl:           {rawDecode: true},
		W6MethodHstAccessGetScVServerAcl:          {rawDecode: true},
		W6MethodHstAccessDeleteScObjectAcl:        {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessDeleteScVServerAcl:       {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessGetVisualView:            {rawDecode: true},
		W6MethodHstAccessCheckToAdmGroup:          {},
		W6MethodHstAccessGetAccessibleFuncAreas:   {rawDecode: true},
		W6MethodHstAccessGetMapFuncAreaToPolicies: {},
		W6MethodHstAccessGetMapFuncAreaToSettings: {},
		W6MethodHstAccessGetMapFuncAreaToTasks:    {},
		W6MethodHstAccessGetMapFuncAreaToReports:  {},
		W6MethodHstAccessAddRole:                  {replayUnsafe: true},
		W6MethodHstAccessUpdateRole:               {replayUnsafe: true},
		W6MethodHstAccessDeleteRole:               {replayUnsafe: true, ackOnly: true},
		W6MethodHstAccessGetRole:                  {},
		W6MethodHstAccessFindRoles:                {replayUnsafe: true, rawDecode: true},
		W6MethodHstAccessGetTrustee:               {},
		W6MethodHstAccessFindTrustees:             {replayUnsafe: true, rawDecode: true},
		W6MethodHstAccessGetPolicyReadonlyNodes:   {},
		W6MethodHstAccessGetSettingsReadonlyNodes: {},
		W6MethodHstAccessIsTaskTypeReadonly:       {},
		W6MethodHstAccessCheckEffectiveRights:     {},

		// SecurityPolicy (14)
		W6MethodSecPolicyAddUser:                     {replayUnsafe: true},
		W6MethodSecPolicyDeleteUser:                  {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicyUpdateUser:                  {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicyGetUsers:                    {},
		W6MethodSecPolicyChangeUserPassword:          {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicyGetCurrentUserId:            {rawDecode: true},
		W6MethodSecPolicyGetCurrentUserTrusteeId:     {},
		W6MethodSecPolicyGetCurrentUserId2:           {rawDecode: true},
		W6MethodSecPolicyUpdateTrustee:               {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicySavePerUserData:             {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicyLoadPerUserData:             {},
		W6MethodSecPolicySavePerUserData2:            {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicyLoadPerUserData2:            {},
		W6MethodSecPolicyIsCurrentUserPassExpiration: {},

		// SecurityPolicy3 (10)
		W6MethodSecPolicy3AddSecurityGroup:               {replayUnsafe: true},
		W6MethodSecPolicy3UpdateSecurityGroup:            {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3DeleteSecurityGroup:            {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3AddUserIntoSecurityGroup:       {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3DeleteUserFromSecurityGroup:    {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3MoveUserIntoOtherSecurityGroup: {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3AddTrusteeIntoSecurityGroup:    {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3DeleteTrusteeFromSecurityGroup: {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3MoveTrusteeIntoOtherSecGroup:   {replayUnsafe: true, ackOnly: true},
		W6MethodSecPolicy3CloseUserConnections:           {replayUnsafe: true, ackOnly: true},

		// TotpGlobalSettings (5)
		W6MethodTotpGlobalSet2FaRequiredForAll: {replayUnsafe: true, ackOnly: true},
		W6MethodTotpGlobalGet2FaRequiredForAll: {},
		W6MethodTotpGlobalSetSettings:          {replayUnsafe: true, ackOnly: true},
		W6MethodTotpGlobalGetSettings:          {rawDecode: true},
		W6MethodTotpGlobalIfCanConfigure2Fa:    {rawDecode: true},

		// TotpUserSettings (7)
		W6MethodTotpUserClearSecret:              {replayUnsafe: true, ackOnly: true},
		W6MethodTotpUserIfCanClear2FaSecret:      {rawDecode: true},
		W6MethodTotpUserAddToTotpRequrementExcep: {replayUnsafe: true, ackOnly: true},
		W6MethodTotpUserIfEnabled2FaForUser:      {},
		W6MethodTotpUserCheck2FaForUser:          {replayUnsafe: true},
		W6MethodTotpUserAddToSetupAllowedList:    {replayUnsafe: true, ackOnly: true},
		W6MethodTotpUserClearSecret2:             {replayUnsafe: true, ackOnly: true},

		// CgwHelper (3)
		W6MethodCgwGetSlaveServerLocation:   {},
		W6MethodCgwGetSlaveServerVsLocation: {},
		W6MethodCgwGetNagentLocation:        {},

		// GatewayConnection (5)
		W6MethodGwPrepareConnection:            {replayUnsafe: true, rawDecode: true},
		W6MethodGwPrepareToSecondaryServer:     {replayUnsafe: true, rawDecode: true},
		W6MethodGwPrepareTunnelConnection:      {replayUnsafe: true, rawDecode: true},
		W6MethodGwPrepareHybridToSecondaryPort: {replayUnsafe: true},
		W6MethodGwCloseHybridToSecondaryPort:   {replayUnsafe: true, ackOnly: true},

		// GroupSync (3)
		W6MethodGroupSyncGetInfo:         {},
		W6MethodGroupSyncGetHostsInfo:    {replayUnsafe: true},
		W6MethodGroupSyncGetDeliveryTime: {},

		// GroupSyncIterator (2)
		W6MethodGroupSyncIterGetNextItems: {replayUnsafe: true, rawDecode: true},
		W6MethodGroupSyncIterRelease:      {replayUnsafe: true, ackOnly: true},

		// ServerHierarchy (6)
		W6MethodSrvHierGetChildServers:  {},
		W6MethodSrvHierGetServerInfo:    {},
		W6MethodSrvHierRegisterServer:   {replayUnsafe: true},
		W6MethodSrvHierDelServer:        {replayUnsafe: true, ackOnly: true},
		W6MethodSrvHierUpdateServer:     {replayUnsafe: true, ackOnly: true},
		W6MethodSrvHierFindSlaveServers: {replayUnsafe: true, rawDecode: true},

		// VServers (9)
		W6MethodVServersGetVServers:        {},
		W6MethodVServersGetVServerInfo:     {},
		W6MethodVServersAddVServerInfo:     {replayUnsafe: true},
		W6MethodVServersUpdateVServerInfo:  {replayUnsafe: true, ackOnly: true},
		W6MethodVServersDelVServer:         {replayUnsafe: true, rawDecode: true},
		W6MethodVServersMoveVServer:        {replayUnsafe: true, rawDecode: true},
		W6MethodVServersSetPermissions:     {replayUnsafe: true, ackOnly: true},
		W6MethodVServersGetPermissions:     {},
		W6MethodVServersRecallCertAndClose: {replayUnsafe: true, ackOnly: true},

		// VServers2 (2)
		W6MethodVServers2GetStatistic:  {},
		W6MethodVServers2GetStatistic2: {},
	}
}

// --- Secret-bearing / redacted structs ---

// W6PasswordChangeRequest holds arguments for SecurityPolicy.ChangeUserPassword.
// Password fields are excluded from JSON marshaling and formatted output.
type W6PasswordChangeRequest struct {
	UserID      int
	OldPassword string `json:"-"`
	NewPassword string `json:"-"`
}

func (r W6PasswordChangeRequest) String() string {
	return fmt.Sprintf("W6PasswordChangeRequest{UserID:%d OldPassword:%s NewPassword:%s}", r.UserID, w6Redacted, w6Redacted)
}

func (r W6PasswordChangeRequest) GoString() string { return r.String() }

// W6TotpCheckRequest holds arguments for TotpUserSettings.Check2FaForUser.
type W6TotpCheckRequest struct {
	Key string `json:"-"`
}

func (r W6TotpCheckRequest) String() string {
	return fmt.Sprintf("W6TotpCheckRequest{Key:%s}", w6Redacted)
}

func (r W6TotpCheckRequest) GoString() string { return r.String() }

// W6GatewayAuthTicket wraps an opaque connection gateway authentication key.
// It is redacted from JSON encoding and string formatting.
type W6GatewayAuthTicket struct {
	AuthKey string `json:"-"`
}

func (t W6GatewayAuthTicket) String() string {
	return fmt.Sprintf("W6GatewayAuthTicket{AuthKey:%s}", w6Redacted)
}

func (t W6GatewayAuthTicket) GoString() string { return t.String() }

// W6HybridGatewaySession wraps an opaque hybrid gateway tunnel session ID.
type W6HybridGatewaySession struct {
	TSessionID string `json:"-"`
}

func (s W6HybridGatewaySession) String() string {
	return fmt.Sprintf("W6HybridGatewaySession{TSessionID:%s}", w6Redacted)
}

func (s W6HybridGatewaySession) GoString() string { return s.String() }

// W6ServerRegistration holds arguments for ServerHierarchy.RegisterServer.
// Certificate bytes are excluded from JSON marshaling and formatted output.
type W6ServerRegistration struct {
	DisplayName    string
	GroupID        int
	CertificateB64 string `json:"-"`
	NetAddress     string
	AdditionalInfo map[string]any
}

func (r W6ServerRegistration) String() string {
	return fmt.Sprintf("W6ServerRegistration{DisplayName:%q GroupID:%d CertificateB64:%s NetAddress:%q}",
		r.DisplayName, r.GroupID, w6Redacted, r.NetAddress)
}

func (r W6ServerRegistration) GoString() string { return r.String() }

// W6UserCredentials wraps sensitive user attributes when creating or updating a user.
type W6UserCredentials struct {
	Name        string
	Password    string `json:"-"`
	Description string
	FullName    string
	Email       string
	Phone       string
	Enabled     bool
}

func (u W6UserCredentials) String() string {
	return fmt.Sprintf("W6UserCredentials{Name:%q Password:%s Enabled:%t}", u.Name, w6Redacted, u.Enabled)
}

func (u W6UserCredentials) GoString() string { return u.String() }

// W6TotpSecretToken wraps any secret/token material returned or handled in TOTP flows.
type W6TotpSecretToken struct {
	Secret string `json:"-"`
	Token  string `json:"-"`
}

func (t W6TotpSecretToken) String() string {
	return fmt.Sprintf("W6TotpSecretToken{Secret:%s Token:%s}", w6Redacted, w6Redacted)
}

func (t W6TotpSecretToken) GoString() string { return t.String() }

// --- Typed domain structs ---

// W6CurrentUser represents SecurityPolicy.GetCurrentUserId result.
type W6CurrentUser struct {
	OK     bool
	UserID int
}

// W6CurrentUserDetails represents SecurityPolicy.GetCurrentUserId2 result.
type W6CurrentUserDetails struct {
	Type        int
	UserID      int
	SystemID    *string
	DisplayName string
}

// W6UserInfo represents a user entry returned by SecurityPolicy.GetUsers.
type W6UserInfo struct {
	ID              int64
	Name            string
	FullName        string
	Description     string
	Email           string
	Phone           string
	Enabled         bool
	Service         bool
	UIS             bool
	PwdForceChange  bool
	PwdStartTime    string
	RequestPassword bool
}

// W6AccessAccount identifies the trustee inside an ACL entry.
type W6AccessAccount struct {
	DN                string
	InternalUserID    int
	IsGlobalOperator  bool
	IsServiceAccount  bool
	SystemID          string
	TrusteeIDRawBytes string
}

// W6AclPermissionEntry represents a permission entry in allowed/denied ACL lists.
type W6AclPermissionEntry struct {
	Account    W6AccessAccount
	Inerasable bool
	ReadOnly   bool
	RawPerms   jsontext.Value
}

// W6AclRoleEntry represents a role assignment entry in an ACL.
type W6AclRoleEntry struct {
	Account    W6AccessAccount
	Inerasable bool
	ReadOnly   bool
	Roles      []string
}

// W6ObjectAcl represents the pAclParams payload returned by GetScObjectAcl / GetScVServerAcl.
type W6ObjectAcl struct {
	Inherited bool
	Allowed   []W6AclPermissionEntry
	Denied    []W6AclPermissionEntry
	Roles     []W6AclRoleEntry
}

// W6AccessorHandle represents an accessor handle returned by FindRoles / FindTrustees / FindSlaveServers.
type W6AccessorHandle struct {
	Count    int64
	Accessor string
}

// W6TotpGlobalConfig represents TotpGlobalSettings.GetTotpGlobalSettings output.
type W6TotpGlobalConfig struct {
	ForbidConfigureMFA bool
	Issuer             string
}

// W6TotpCapability represents boolean capability + bLoggedInUsing2FA out-param responses.
type W6TotpCapability struct {
	Allowed         bool
	LoggedInUsing2F bool
}

// W6GroupSyncPage represents GroupSyncIterator.GetNextItems output.
type W6GroupSyncPage struct {
	Count int64
	EOF   bool
	Data  jsontext.Value
}

// W6ActionGuidResult represents async mutation results returning strActionGuid (DelVServer, MoveVServer).
type W6ActionGuidResult struct {
	ActionGUID string
}

// W6VServerStatistic represents VServers2.GetVServerStatistic / GetVServerStatistic2 output.
type W6VServerStatistic struct {
	Agents    int64
	Created   string
	Groups    int64
	Hosts     int64
	Licenses  jsontext.Value
	MDMiOS    int64
	Mobiles   int64
	Products  jsontext.Value
	Products2 jsontext.Value
	Users     int64
}

// --- Request builders ---

// HstAccessControl builders

func W6BuildGetScObjectAcl(objID, objType int) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"nObjId":   objID,
		"nObjType": objType,
	}, nil
}

func W6BuildGetScVServerAcl(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"nId": vserverID}, nil
}

func W6BuildModifyOrSetScObjectAcl(objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", w6ErrInvalidArg)
	}
	if aclParams == nil {
		return nil, fmt.Errorf("%w: pAclParams is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"nObjId":               objID,
		"nObjType":             objType,
		"pAclParams":           aclParams,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildModifyOrSetScVServerAcl(vserverID int, aclParams map[string]any, checkCurrentUserAce bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	if aclParams == nil {
		return nil, fmt.Errorf("%w: pAclParams is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"nId":                  vserverID,
		"pAclParams":           aclParams,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildDeleteScObjectAcl(objID, objType int, checkCurrentUserAce bool) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"nObjId":               objID,
		"nObjType":             objType,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildDeleteScVServerAcl(vserverID int, checkCurrentUserAce bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"nId":                  vserverID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildGetVisualViewForAccessRights(langCode string, objID, objType int) (map[string]any, error) {
	if strings.TrimSpace(langCode) == "" {
		return nil, fmt.Errorf("%w: wstrLangCode is required", w6ErrInvalidArg)
	}
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"wstrLangCode": langCode,
		"nObjId":       objID,
		"nObjType":     objType,
	}, nil
}

func W6BuildAccessCheckToAdmGroup(groupID int, accessMask uint32, funcArea, product, version string) (map[string]any, error) {
	if strings.TrimSpace(funcArea) == "" {
		return nil, fmt.Errorf("%w: szwFuncArea is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lGroupId":     groupID,
		"dwAccessMask": accessMask,
		"szwFuncArea":  funcArea,
		"szwProduct":   product,
		"szwVersion":   version,
	}, nil
}

func W6BuildGetAccessibleFuncAreas(groupID int, accessMask uint32, product, version string, invert bool) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lGroupId":     groupID,
		"dwAccessMask": accessMask,
		"szwProduct":   product,
		"szwVersion":   version,
		"bInvert":      invert,
	}, nil
}

func W6BuildFuncAreaMapping(product, version string) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"szwProduct": product,
		"szwVersion": version,
	}, nil
}

func W6BuildAddRole(roleData map[string]any) (map[string]any, error) {
	if roleData == nil {
		return nil, fmt.Errorf("%w: pRoleData is required", w6ErrInvalidArg)
	}
	return map[string]any{"pRoleData": roleData}, nil
}

func W6BuildUpdateRole(roleID int, roleData map[string]any, protection bool) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	if roleData == nil {
		return nil, fmt.Errorf("%w: pRoleData is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"nId":         roleID,
		"pRoleData":   roleData,
		"bProtection": protection,
	}, nil
}

func W6BuildDeleteRole(roleID int, protection bool) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"nId":         roleID,
		"bProtection": protection,
	}, nil
}

func W6BuildGetRole(roleID int, fields []string) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", w6ErrInvalidArg)
	}
	if err := w6ValidateNonEmptyFields("pFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nId":             roleID,
		"pFieldsToReturn": w6CopyStrings(fields),
	}, nil
}

func W6BuildFindRoles(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (map[string]any, error) {
	if err := w6ValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	return w6BuildFindRequest(filter, fieldsToReturn, fieldsToOrder, maxLifeTime), nil
}

func W6BuildGetTrustee(trusteeID int, fields []string) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive int (int64 trustee IDs trigger KLSTD 1192)", w6ErrInvalidArg)
	}
	if err := w6ValidateNonEmptyFields("pFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nId":             trusteeID,
		"pFieldsToReturn": w6CopyStrings(fields),
	}, nil
}

func W6BuildFindTrustees(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (map[string]any, error) {
	if err := w6ValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	return w6BuildFindRequest(filter, fieldsToReturn, fieldsToOrder, maxLifeTime), nil
}

func W6BuildGetPolicyReadonlyNodes(groupID int, product, version, sectionName string, policySection map[string]any) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	if policySection == nil {
		policySection = map[string]any{}
	}
	return map[string]any{
		"lGroupId":       groupID,
		"szwProduct":     product,
		"szwVersion":     version,
		"szwSectionName": sectionName,
		"pPolicySection": policySection,
	}, nil
}

func W6BuildGetSettingsReadonlyNodes(groupID int, product, version, sectionName string, settingsSection map[string]any) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	if settingsSection == nil {
		settingsSection = map[string]any{}
	}
	return map[string]any{
		"lGroupId":         groupID,
		"szwProduct":       product,
		"szwVersion":       version,
		"szwSectionName":   sectionName,
		"pSettingsSection": settingsSection,
	}, nil
}

func W6BuildIsTaskTypeReadonly(groupID int, product, version, taskTypeName string) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lGroupId":        groupID,
		"szwProduct":      product,
		"szwVersion":      version,
		"szwTaskTypeName": taskTypeName,
	}, nil
}

func W6BuildCheckEffectiveRights(vserverID int, trusteeID int64, product, version string, accessRights map[string]any) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", w6ErrInvalidArg)
	}
	if accessRights == nil {
		accessRights = map[string]any{}
	}
	return map[string]any{
		"nVServerId":    vserverID,
		"llTrusteeId":   trusteeID, // Plain JSON int64 verified live.
		"szwProduct":    product,
		"szwVersion":    version,
		"pAccessRights": accessRights,
	}, nil
}

// SecurityPolicy builders

// W6BuildGetUsers constructs a SecurityPolicy.GetUsers request.
// Live quirk: lUserId must be non-zero (-1 for all users); lVsId=-1 duplicates rows on KSC 17.
func W6BuildGetUsers(userID, vserverID int) (map[string]any, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-zero (use -1 for all users)", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId": userID,
		"lVsId":   vserverID,
	}, nil
}

func W6BuildAddUser(user W6UserCredentials) (map[string]any, error) {
	if strings.TrimSpace(user.Name) == "" {
		return nil, fmt.Errorf("%w: user name is required", w6ErrInvalidArg)
	}
	pUser := map[string]any{
		W6AttrUserName:        user.Name,
		W6AttrUserFullName:    user.FullName,
		W6AttrUserDescription: user.Description,
		W6AttrUserMail:        user.Email,
		W6AttrUserPhone:       user.Phone,
		W6AttrUserEnabled:     user.Enabled,
	}
	if user.Password != "" {
		pUser["KLSPL_USER_PASSWORD"] = user.Password
	}
	return map[string]any{"pUser": pUser}, nil
}

func W6BuildDeleteUser(userID int) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lUserId": userID}, nil
}

func W6BuildUpdateUser(userID int, user map[string]any) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", w6ErrInvalidArg)
	}
	if user == nil {
		return nil, fmt.Errorf("%w: pUser is required", w6ErrInvalidArg)
	}
	return map[string]any{"lUserId": userID, "pUser": user}, nil
}

func W6BuildChangeUserPassword(req W6PasswordChangeRequest) (map[string]any, error) {
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", w6ErrInvalidArg)
	}
	if req.NewPassword == "" {
		return nil, fmt.Errorf("%w: new password is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId":         req.UserID,
		"wstrOldPassword": req.OldPassword,
		"wstrNewPassword": req.NewPassword,
	}, nil
}

func W6BuildUpdateTrustee(trusteeID int64, userData map[string]any) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId": trusteeID,
		"pUserData":   userData,
	}, nil
}

func W6BuildSavePerUserData(userData map[string]any) (map[string]any, error) {
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", w6ErrInvalidArg)
	}
	return map[string]any{"pUserData": userData}, nil
}

// W6BuildLoadPerUserData2 builds a LoadPerUserData2 request.
// Live quirk: binUserId must be a plain JSON string (not {"type":"binary"}).
func W6BuildLoadPerUserData2(userID int, binUserID string, vserverID int) (map[string]any, error) {
	if userID < 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-negative", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId":    userID,
		"binUserId":  binUserID,
		"nVServerId": vserverID,
	}, nil
}

func W6BuildSavePerUserData2(userID int, binUserID string, vserverID int, userData map[string]any) (map[string]any, error) {
	if userID < 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-negative", w6ErrInvalidArg)
	}
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId":    userID,
		"binUserId":  binUserID,
		"nVServerId": vserverID,
		"pUserData":  userData,
	}, nil
}

// SecurityPolicy3 builders

func W6BuildAddSecurityGroup(grpParams map[string]any, vserverID int) (map[string]any, error) {
	if grpParams == nil {
		return nil, fmt.Errorf("%w: pGrpParams is required", w6ErrInvalidArg)
	}
	return map[string]any{"pGrpParams": grpParams, "lVsId": vserverID}, nil
}

func W6BuildUpdateSecurityGroup(grpID int, grpParams map[string]any) (map[string]any, error) {
	if grpID <= 0 {
		return nil, fmt.Errorf("%w: lGrpId must be positive", w6ErrInvalidArg)
	}
	if grpParams == nil {
		return nil, fmt.Errorf("%w: pGrpParams is required", w6ErrInvalidArg)
	}
	return map[string]any{"lGrpId": grpID, "pGrpParams": grpParams}, nil
}

func W6BuildDeleteSecurityGroup(grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if grpID <= 0 {
		return nil, fmt.Errorf("%w: lGrpId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lGrpId": grpID, "bCheckCurrentUserAce": checkCurrentUserAce}, nil
}

func W6BuildUserSecurityGroupOp(userID, grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if userID <= 0 || grpID <= 0 {
		return nil, fmt.Errorf("%w: lUserId and lGrpId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId":              userID,
		"lGrpId":               grpID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildMoveUserSecurityGroup(userID, grpFrom, grpTo int, checkCurrentUserAce bool) (map[string]any, error) {
	if userID <= 0 || grpFrom <= 0 || grpTo <= 0 {
		return nil, fmt.Errorf("%w: lUserId, lGrpIdFrom, and lGrpIdTo must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"lUserId":              userID,
		"lGrpIdFrom":           grpFrom,
		"lGrpIdTo":             grpTo,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildTrusteeSecurityGroupOp(trusteeID int64, grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if trusteeID <= 0 || grpID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId and lGrpId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":          trusteeID,
		"lGrpId":               grpID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildMoveTrusteeSecurityGroup(trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) (map[string]any, error) {
	if trusteeID <= 0 || grpFrom <= 0 || grpTo <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId, lGrpIdFrom, and lGrpIdTo must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":          trusteeID,
		"lGrpIdFrom":           grpFrom,
		"lGrpIdTo":             grpTo,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func W6BuildCloseUserConnections(userID int) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lUserId": userID}, nil
}

// TotpGlobalSettings & TotpUserSettings builders

func W6BuildSet2FaRequiredForAll(required bool) map[string]any {
	return map[string]any{"bRequiredForAll": required}
}

func W6BuildSetTotpGlobalSettings(cfg W6TotpGlobalConfig) map[string]any {
	return map[string]any{
		"pSettings": map[string]any{
			W6AttrTotpForbidConfigureMFA: cfg.ForbidConfigureMFA,
			W6AttrTotpIssuer:             cfg.Issuer,
		},
	}
}

func W6BuildTrusteeIDRequest(trusteeID int64) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	// Plain JSON int64 verified live; {"type":"long"} fails with KLSTD 1192.
	return map[string]any{"llTrusteeId": trusteeID}, nil
}

func W6BuildAddUserToTotpRequrementExceptions(trusteeID int64, inExceptions bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":   trusteeID,
		"bInExceptions": inExceptions,
	}, nil
}

func W6BuildCheck2FaForUser(req W6TotpCheckRequest) (map[string]any, error) {
	if strings.TrimSpace(req.Key) == "" {
		return nil, fmt.Errorf("%w: wstrKey is required", w6ErrInvalidArg)
	}
	return map[string]any{"wstrKey": req.Key}, nil
}

func W6BuildAddUserToSetupAllowedList(trusteeID int64, add bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId": trusteeID,
		"bAdd":        add,
	}, nil
}

func W6BuildClearUserSecret2(trusteeID int64, addToSetupAllowed bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":            trusteeID,
		"bAddToSetupAllowedList": addToSetupAllowed,
	}, nil
}

// CgwHelper & GatewayConnection builders

func W6BuildGetSlaveServerLocation(slaveServerID int) (map[string]any, error) {
	if slaveServerID <= 0 {
		return nil, fmt.Errorf("%w: nSlaveServerId must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"nSlaveServerId": slaveServerID}, nil
}

func W6BuildGetSlaveServerVsLocation(slaveServerID int, vsDisplayName string) (map[string]any, error) {
	if slaveServerID <= 0 {
		return nil, fmt.Errorf("%w: nSlaveServerId must be positive", w6ErrInvalidArg)
	}
	if strings.TrimSpace(vsDisplayName) == "" {
		return nil, fmt.Errorf("%w: wsVirtualServerDisplayName is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"nSlaveServerId":             slaveServerID,
		"wsVirtualServerDisplayName": vsDisplayName,
	}, nil
}

func W6BuildGetNagentLocation(hostName string) (map[string]any, error) {
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("%w: wsHostName is required", w6ErrInvalidArg)
	}
	return map[string]any{"wsHostName": hostName}, nil
}

func W6BuildPrepareGatewayConnection(locations []map[string]any) (map[string]any, error) {
	if len(locations) == 0 {
		return nil, fmt.Errorf("%w: pLocations must be non-empty", w6ErrInvalidArg)
	}
	return map[string]any{"pLocations": locations}, nil
}

func W6BuildPrepareGatewayToSecondaryServer(srvInstanceID string) (map[string]any, error) {
	if strings.TrimSpace(srvInstanceID) == "" {
		return nil, fmt.Errorf("%w: srvInstanceId is required", w6ErrInvalidArg)
	}
	return map[string]any{"srvInstanceId": srvInstanceID}, nil
}

func W6BuildPrepareTunnelConnection(locations []map[string]any, targetHostName string, targetPort int) (map[string]any, error) {
	if len(locations) == 0 {
		return nil, fmt.Errorf("%w: pLocations must be non-empty", w6ErrInvalidArg)
	}
	if strings.TrimSpace(targetHostName) == "" {
		return nil, fmt.Errorf("%w: szwTargetHostName is required", w6ErrInvalidArg)
	}
	if targetPort <= 0 || targetPort > 65535 {
		return nil, fmt.Errorf("%w: nTargetPort must be 1..65535", w6ErrInvalidArg)
	}
	return map[string]any{
		"pLocations":        locations,
		"szwTargetHostName": targetHostName,
		"nTargetPort":       targetPort,
	}, nil
}

func W6BuildPrepareHybridGateway(slaveInstanceID, targetHostID, targetCertPubB64 string, targetPort int) (map[string]any, error) {
	if strings.TrimSpace(slaveInstanceID) == "" || strings.TrimSpace(targetHostID) == "" {
		return nil, fmt.Errorf("%w: server instance ID and target host ID are required", w6ErrInvalidArg)
	}
	if targetPort <= 0 || targetPort > 65535 {
		return nil, fmt.Errorf("%w: nTargetPort must be 1..65535", w6ErrInvalidArg)
	}
	return map[string]any{
		"wstrTargetSlaveServerInstanceId": slaveInstanceID,
		"wstrTargetHostId":                targetHostID,
		"pTargetCertPub":                  targetCertPubB64,
		"nTargetPort":                     targetPort,
	}, nil
}

func W6BuildCloseHybridGateway(session W6HybridGatewaySession) (map[string]any, error) {
	if strings.TrimSpace(session.TSessionID) == "" {
		return nil, fmt.Errorf("%w: szwTSessionId is required", w6ErrInvalidArg)
	}
	return map[string]any{"szwTSessionId": session.TSessionID}, nil
}

// GroupSync & GroupSyncIterator builders

func W6BuildGetSyncInfo(syncID int, fields []string) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", w6ErrInvalidArg)
	}
	if err := w6ValidateNonEmptyFields("arrFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nSync":             syncID,
		"arrFieldsToReturn": w6CopyStrings(fields),
	}, nil
}

func W6BuildGetSyncHostsInfo(syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", w6ErrInvalidArg)
	}
	if err := w6ValidateNonEmptyFields("arrFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	return map[string]any{
		"nSync":             syncID,
		"arrFieldsToReturn": w6CopyStrings(fieldsToReturn),
		"arrFieldsToOrder":  w6CopyStrings(fieldsToOrder),
		"nLifeTime":         lifeTime,
	}, nil
}

func W6BuildGetSyncDeliveryTime(syncID int, hostID string) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", w6ErrInvalidArg)
	}
	if strings.TrimSpace(hostID) == "" {
		return nil, fmt.Errorf("%w: szwHostId is required", w6ErrInvalidArg)
	}
	return map[string]any{"nSync": syncID, "szwHostId": hostID}, nil
}

func W6BuildGroupSyncIterGetNext(iterator string, count int) (map[string]any, error) {
	if strings.TrimSpace(iterator) == "" {
		return nil, fmt.Errorf("%w: szwIterator is required", w6ErrInvalidArg)
	}
	if count <= 0 {
		return nil, fmt.Errorf("%w: nCount must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"szwIterator": iterator, "nCount": count}, nil
}

func W6BuildGroupSyncIterRelease(iterator string) (map[string]any, error) {
	if strings.TrimSpace(iterator) == "" {
		return nil, fmt.Errorf("%w: szwIterator is required", w6ErrInvalidArg)
	}
	return map[string]any{"szwIterator": iterator}, nil
}

// ServerHierarchy builders

func W6BuildGetChildServers(groupID int) map[string]any {
	return map[string]any{"nGroupId": groupID}
}

func W6BuildGetServerInfo(serverID int, fields []string) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", w6ErrInvalidArg)
	}
	if err := w6ValidateNonEmptyFields("pFields", fields); err != nil {
		return nil, err
	}
	return map[string]any{"lServer": serverID, "pFields": w6CopyStrings(fields)}, nil
}

func W6BuildRegisterServer(req W6ServerRegistration) (map[string]any, error) {
	if strings.TrimSpace(req.DisplayName) == "" {
		return nil, fmt.Errorf("%w: wstrDisplName is required", w6ErrInvalidArg)
	}
	if req.AdditionalInfo == nil {
		req.AdditionalInfo = map[string]any{}
	}
	return map[string]any{
		"wstrDisplName":   req.DisplayName,
		"nGroupId":        req.GroupID,
		"pCertificate":    req.CertificateB64,
		"wstrNetAddress":  req.NetAddress,
		"pAdditionalInfo": req.AdditionalInfo,
	}, nil
}

func W6BuildDelServer(serverID int) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lServer": serverID}, nil
}

func W6BuildUpdateServer(serverID int, info map[string]any) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", w6ErrInvalidArg)
	}
	if info == nil {
		return nil, fmt.Errorf("%w: pInfo is required", w6ErrInvalidArg)
	}
	return map[string]any{"lServer": serverID, "pInfo": info}, nil
}

func W6BuildFindSlaveServers(filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (map[string]any, error) {
	if err := w6ValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	if params == nil {
		params = map[string]any{}
	}
	return map[string]any{
		"wstrFilter":      filter,
		"pFieldsToReturn": w6CopyStrings(fieldsToReturn),
		"pFieldsToOrder":  w6CopyStrings(fieldsToOrder),
		"pParams":         params,
		"lMaxLifeTime":    maxLifeTime,
	}, nil
}

// VServers & VServers2 builders

func W6BuildGetVServers(parentGroup int) map[string]any {
	return map[string]any{"lParentGroup": parentGroup}
}

func W6BuildGetVServerInfo(vserverID int, fields []string) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	if fields == nil {
		fields = []string{}
	}
	return map[string]any{"lVServer": vserverID, "pFields2Return": w6CopyStrings(fields)}, nil
}

func W6BuildAddVServerInfo(displayName string, parentGroup int) (map[string]any, error) {
	if strings.TrimSpace(displayName) == "" {
		return nil, fmt.Errorf("%w: strDisplayName is required", w6ErrInvalidArg)
	}
	return map[string]any{"strDisplayName": displayName, "lParentGroup": parentGroup}, nil
}

func W6BuildUpdateVServerInfo(vserverID int, info map[string]any) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	if info == nil {
		return nil, fmt.Errorf("%w: pInfo is required", w6ErrInvalidArg)
	}
	return map[string]any{"lVServer": vserverID, "pInfo": info}, nil
}

func W6BuildDelVServer(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

func W6BuildMoveVServer(vserverID, newParentGroup int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lVServer": vserverID, "lNewParentGroup": newParentGroup}, nil
}

func W6BuildSetVServerPermissions(vserverID int, permissions map[string]any, protection bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	if permissions == nil {
		return nil, fmt.Errorf("%w: pPermissions is required", w6ErrInvalidArg)
	}
	return map[string]any{
		"lVServer":     vserverID,
		"pPermissions": permissions,
		"bProtection":  protection,
	}, nil
}

func W6BuildGetVServerPermissions(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

func W6BuildRecallCertAndCloseConnections(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", w6ErrInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

// W6BuildGetVServerStatistic rejects negative IDs because live KSC 17 fails on lVsId=-1.
func W6BuildGetVServerStatistic(vserverID int) (map[string]any, error) {
	if vserverID < 0 {
		return nil, fmt.Errorf("%w: lVsId must be non-negative (use 0 for main server)", w6ErrInvalidArg)
	}
	return map[string]any{"lVsId": vserverID}, nil
}

func W6BuildGetVServerStatistic2(vserverID, maxAgentInactivityDays int) (map[string]any, error) {
	if maxAgentInactivityDays < 0 {
		return nil, fmt.Errorf("%w: nMaxAgentInactivityDays must be non-negative", w6ErrInvalidArg)
	}
	return map[string]any{
		"lVsId":                   vserverID,
		"nMaxAgentInactivityDays": maxAgentInactivityDays,
	}, nil
}

// --- Response decoders ---

func W6DecodeCurrentUser(body []byte) (W6CurrentUser, error) {
	var wire struct {
		OK     bool `json:"PxgRetVal"`
		UserID int  `json:"lUserId"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return W6CurrentUser{}, err
	}
	return W6CurrentUser{OK: wire.OK, UserID: wire.UserID}, nil
}

func W6DecodeCurrentUserDetails(body []byte) (W6CurrentUserDetails, error) {
	var wire struct {
		Type        int     `json:"nType"`
		UserID      int     `json:"lUserId"`
		SystemID    *string `json:"binSystemId"`
		DisplayName string  `json:"wstrDisplayName"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return W6CurrentUserDetails{}, err
	}
	return W6CurrentUserDetails{
		Type:        wire.Type,
		UserID:      wire.UserID,
		SystemID:    wire.SystemID,
		DisplayName: wire.DisplayName,
	}, nil
}

func W6DecodeUsers(raw jsontext.Value) ([]W6UserInfo, error) {
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]W6UserInfo, 0, len(items))
	for _, item := range items {
		unwrapped, err := w6UnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		u := W6UserInfo{
			ID:              w6ReadInt64(m[W6AttrUserID]),
			Name:            w6ReadString(m[W6AttrUserName]),
			FullName:        w6ReadString(m[W6AttrUserFullName]),
			Description:     w6ReadString(m[W6AttrUserDescription]),
			Email:           w6ReadString(m[W6AttrUserMail]),
			Phone:           w6ReadString(m[W6AttrUserPhone]),
			Enabled:         w6ReadBool(m[W6AttrUserEnabled]),
			Service:         w6ReadBool(m[W6AttrUserService]),
			UIS:             w6ReadBool(m[W6AttrUserUIS]),
			PwdForceChange:  w6ReadBool(m[W6AttrUserPwdForceChange]),
			PwdStartTime:    w6ReadDateTime(m[W6AttrUserPwdStartTime]),
			RequestPassword: w6ReadBool(m[W6AttrUserRequestPassword]),
		}
		out = append(out, u)
	}
	return out, nil
}

func W6DecodeObjectAcl(body []byte) (W6ObjectAcl, error) {
	var wire struct {
		ACL jsontext.Value `json:"pAclParams"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || len(wire.ACL) == 0 {
		return W6ObjectAcl{}, ErrMalformedResponse
	}
	var m struct {
		Inherited bool             `json:"inherited"`
		Allowed   []jsontext.Value `json:"allowed"`
		Denied    []jsontext.Value `json:"denied"`
		Roles     []jsontext.Value `json:"roles"`
	}
	if err := json.Unmarshal(wire.ACL, &m); err != nil {
		return W6ObjectAcl{}, ErrMalformedResponse
	}
	res := W6ObjectAcl{Inherited: m.Inherited}
	var err error
	if res.Allowed, err = w6DecodeAclPermList(m.Allowed); err != nil {
		return W6ObjectAcl{}, err
	}
	if res.Denied, err = w6DecodeAclPermList(m.Denied); err != nil {
		return W6ObjectAcl{}, err
	}
	if res.Roles, err = w6DecodeAclRoleList(m.Roles); err != nil {
		return W6ObjectAcl{}, err
	}
	return res, nil
}

func W6DecodeAccessibleFuncAreas(body []byte) ([]string, error) {
	var wire struct {
		Areas []string `json:"pFuncAreasArray"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return nil, err
	}
	if wire.Areas == nil {
		wire.Areas = []string{}
	}
	return wire.Areas, nil
}

func W6DecodeVisualView(body []byte) (jsontext.Value, error) {
	var wire struct {
		View jsontext.Value `json:"pViewParams"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || len(wire.View) == 0 {
		return nil, ErrMalformedResponse
	}
	return wire.View, nil
}

func W6DecodeAccessorHandle(body []byte) (W6AccessorHandle, error) {
	var wire struct {
		Count    int64  `json:"PxgRetVal"`
		Accessor string `json:"strAccessor"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || wire.Accessor == "" {
		return W6AccessorHandle{}, ErrMalformedResponse
	}
	return W6AccessorHandle{Count: wire.Count, Accessor: wire.Accessor}, nil
}

func W6DecodeSlaveServersHandle(body []byte) (W6AccessorHandle, error) {
	var wire struct {
		Count    int64  `json:"PxgRetVal"`
		Iterator string `json:"wstrIterator"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || wire.Iterator == "" {
		return W6AccessorHandle{}, ErrMalformedResponse
	}
	return W6AccessorHandle{Count: wire.Count, Accessor: wire.Iterator}, nil
}

func W6DecodeTotpGlobalConfig(body []byte) (W6TotpGlobalConfig, error) {
	var wire struct {
		Settings struct {
			Forbid bool   `json:"TotpForbidConfigureMFA"`
			Issuer string `json:"TotpIssuer"`
		} `json:"pSettings"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return W6TotpGlobalConfig{}, err
	}
	return W6TotpGlobalConfig{
		ForbidConfigureMFA: wire.Settings.Forbid,
		Issuer:             wire.Settings.Issuer,
	}, nil
}

func W6DecodeTotpCapability(body []byte) (W6TotpCapability, error) {
	var wire struct {
		Allowed bool `json:"PxgRetVal"`
		MFA     bool `json:"bLoggedInUsing2FA"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return W6TotpCapability{}, err
	}
	return W6TotpCapability{Allowed: wire.Allowed, LoggedInUsing2F: wire.MFA}, nil
}

func W6DecodeGatewayAuthTicket(body []byte) (W6GatewayAuthTicket, error) {
	var wire struct {
		AuthKey string `json:"wstrAuthKey"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || wire.AuthKey == "" {
		return W6GatewayAuthTicket{}, ErrMalformedResponse
	}
	return W6GatewayAuthTicket{AuthKey: wire.AuthKey}, nil
}

func W6DecodeHybridGatewaySession(raw jsontext.Value) (W6HybridGatewaySession, error) {
	var sid string
	if err := json.Unmarshal(raw, &sid); err != nil || sid == "" {
		return W6HybridGatewaySession{}, ErrMalformedResponse
	}
	return W6HybridGatewaySession{TSessionID: sid}, nil
}

func W6DecodeGroupSyncPage(body []byte) (W6GroupSyncPage, error) {
	var wire struct {
		Count int64          `json:"PxgRetVal"`
		EOF   bool           `json:"bEOF"`
		Data  jsontext.Value `json:"pData"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil {
		return W6GroupSyncPage{}, err
	}
	return W6GroupSyncPage{Count: wire.Count, EOF: wire.EOF, Data: wire.Data}, nil
}

func W6DecodeActionGuid(body []byte) (W6ActionGuidResult, error) {
	var wire struct {
		ActionGUID string `json:"strActionGuid"`
	}
	if err := w6UnmarshalRaw(body, &wire); err != nil || wire.ActionGUID == "" {
		return W6ActionGuidResult{}, ErrMalformedResponse
	}
	return W6ActionGuidResult{ActionGUID: wire.ActionGUID}, nil
}

func W6DecodeVServerStatistic(raw jsontext.Value) (W6VServerStatistic, error) {
	unwrapped, err := w6UnwrapParams(raw)
	if err != nil {
		return W6VServerStatistic{}, err
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(unwrapped, &m); err != nil {
		return W6VServerStatistic{}, ErrMalformedResponse
	}
	return W6VServerStatistic{
		Agents:    w6ReadInt64(m[W6AttrVServerAgents]),
		Created:   w6ReadDateTime(m[W6AttrVServerCreated]),
		Groups:    w6ReadInt64(m[W6AttrVServerGroups]),
		Hosts:     w6ReadInt64(m[W6AttrVServerHosts]),
		Licenses:  m[W6AttrVServerLicenses],
		MDMiOS:    w6ReadInt64(m[W6AttrVServerMDMiOS]),
		Mobiles:   w6ReadInt64(m[W6AttrVServerMobiles]),
		Products:  m[W6AttrVServerProducts],
		Products2: m[W6AttrVServerProducts2],
		Users:     w6ReadInt64(m[W6AttrVServerUsers]),
	}, nil
}

// --- Private w6* helpers ---

func w6ValidateNonEmptyFields(param string, fields []string) error {
	if len(fields) == 0 {
		return fmt.Errorf("%w: %s must be non-empty", w6ErrInvalidArg, param)
	}
	for _, f := range fields {
		if strings.TrimSpace(f) == "" {
			return fmt.Errorf("%w: %s contains empty field name", w6ErrInvalidArg, param)
		}
	}
	return nil
}

func w6CopyStrings(src []string) []string {
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func w6BuildFindRequest(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) map[string]any {
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	return map[string]any{
		"strFilter":       filter,
		"pFieldsToReturn": w6CopyStrings(fieldsToReturn),
		"pFieldsToOrder":  w6CopyStrings(fieldsToOrder),
		"lMaxLifeTime":    maxLifeTime,
	}
}

func w6UnmarshalRaw(body []byte, dst any) error {
	if err := json.Unmarshal(body, dst); err != nil {
		return ErrMalformedResponse
	}
	return nil
}

func w6UnwrapParams(raw jsontext.Value) (jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var wrap struct {
		Type  string         `json:"type"`
		Value jsontext.Value `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && wrap.Type == "params" {
		if len(wrap.Value) == 0 || wrap.Value.Kind() == 'n' {
			return jsontext.Value("{}"), nil
		}
		return wrap.Value, nil
	}
	return raw, nil
}

func w6ReadString(raw jsontext.Value) string {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}

func w6ReadBool(raw jsontext.Value) bool {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false
	}
	return b
}

func w6ReadInt64(raw jsontext.Value) int64 {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0
	}
	v, _, _, err := DecodePxgInt64(raw)
	if err != nil {
		return 0
	}
	return v
}

func w6ReadDateTime(raw jsontext.Value) string {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return ""
	}
	if raw.Kind() == '{' {
		var dt struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &dt); err == nil && dt.Type == "datetime" {
			return dt.Value
		}
	}
	return w6ReadString(raw)
}

func w6DecodeAccount(raw jsontext.Value) (W6AccessAccount, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return W6AccessAccount{}, nil
	}
	unwrapped, err := w6UnwrapParams(raw)
	if err != nil {
		return W6AccessAccount{}, err
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(unwrapped, &m); err != nil {
		return W6AccessAccount{}, ErrMalformedResponse
	}
	return W6AccessAccount{
		DN:               w6ReadString(m["dn"]),
		InternalUserID:   int(w6ReadInt64(m["kscInternalUserId"])),
		IsGlobalOperator: w6ReadBool(m["bUserGloper"]),
		IsServiceAccount: w6ReadBool(m["bUserService"]),
		SystemID:         w6ReadString(m["systemId"]),
	}, nil
}

func w6DecodeAclPermList(items []jsontext.Value) ([]W6AclPermissionEntry, error) {
	out := make([]W6AclPermissionEntry, 0, len(items))
	for _, item := range items {
		unwrapped, err := w6UnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		acct, err := w6DecodeAccount(m["account"])
		if err != nil {
			return nil, err
		}
		out = append(out, W6AclPermissionEntry{
			Account:    acct,
			Inerasable: w6ReadBool(m["inerasable"]),
			ReadOnly:   w6ReadBool(m["read_only"]),
			RawPerms:   m["permissions"],
		})
	}
	return out, nil
}

func w6DecodeAclRoleList(items []jsontext.Value) ([]W6AclRoleEntry, error) {
	out := make([]W6AclRoleEntry, 0, len(items))
	for _, item := range items {
		unwrapped, err := w6UnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		acct, err := w6DecodeAccount(m["account"])
		if err != nil {
			return nil, err
		}
		var roles []string
		if len(m["roles"]) > 0 {
			if err := json.Unmarshal(m["roles"], &roles); err != nil {
				return nil, ErrMalformedResponse
			}
		}
		out = append(out, W6AclRoleEntry{
			Account:    acct,
			Inerasable: w6ReadBool(m["inerasable"]),
			ReadOnly:   w6ReadBool(m["read_only"]),
			Roles:      roles,
		})
	}
	return out, nil
}
