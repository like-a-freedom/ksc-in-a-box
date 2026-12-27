package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodSecPolicyAddUser                     = "/api/v1.0/SecurityPolicy.AddUser"
	MethodSecPolicyDeleteUser                  = "/api/v1.0/SecurityPolicy.DeleteUser"
	MethodSecPolicyUpdateUser                  = "/api/v1.0/SecurityPolicy.UpdateUser"
	MethodSecPolicyGetUsers                    = "/api/v1.0/SecurityPolicy.GetUsers"
	MethodSecPolicyChangeUserPassword          = "/api/v1.0/SecurityPolicy.ChangeUserPassword"
	MethodSecPolicyGetCurrentUserId            = "/api/v1.0/SecurityPolicy.GetCurrentUserId"
	MethodSecPolicyGetCurrentUserTrusteeId     = "/api/v1.0/SecurityPolicy.GetCurrentUserTrusteeId"
	MethodSecPolicyGetCurrentUserId2           = "/api/v1.0/SecurityPolicy.GetCurrentUserId2"
	MethodSecPolicyUpdateTrustee               = "/api/v1.0/SecurityPolicy.UpdateTrustee"
	MethodSecPolicySavePerUserData             = "/api/v1.0/SecurityPolicy.SavePerUserData"
	MethodSecPolicyLoadPerUserData             = "/api/v1.0/SecurityPolicy.LoadPerUserData"
	MethodSecPolicySavePerUserData2            = "/api/v1.0/SecurityPolicy.SavePerUserData2"
	MethodSecPolicyLoadPerUserData2            = "/api/v1.0/SecurityPolicy.LoadPerUserData2"
	MethodSecPolicyIsCurrentUserPassExpiration = "/api/v1.0/SecurityPolicy.IsCurrentUserPassExpiration"
	AttrUserID                                 = "KLSPL_USER_ID"
	AttrUserName                               = "KLSPL_USER_NAME"
	AttrUserFullName                           = "KLSPL_USER_FULL_NAME"
	AttrUserDescription                        = "KLSPL_USER_DESCRIPTION"
	AttrUserMail                               = "KLSPL_USER_MAIL"
	AttrUserPhone                              = "KLSPL_USER_PHONE"
	AttrUserEnabled                            = "KLSPL_USER_ENABLED"
	AttrUserService                            = "KLSPL_USER_SERVICE"
	AttrUserUIS                                = "KLSPL_USER_UIS"
	AttrUserPwdForceChange                     = "KLSPL_USER_PWD_FORCE_CHANGE"
	AttrUserPwdStartTime                       = "KLSPL_USER_PWD_START_TIME"
	AttrUserRequestPassword                    = "KLSPL_USER_REQUEST_PASSWORD"
)

// CurrentUser represents SecurityPolicy.GetCurrentUserId result.
type CurrentUser struct {
	OK     bool
	UserID int
}

// CurrentUserDetails represents SecurityPolicy.GetCurrentUserId2 result.
type CurrentUserDetails struct {
	Type        int
	UserID      int
	SystemID    *string
	DisplayName string
}

// UserInfo represents a user entry returned by SecurityPolicy.GetUsers.
type UserInfo struct {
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

func BuildSavePerUserData(userData map[string]any) (map[string]any, error) {
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", errInvalidArg)
	}
	return map[string]any{"pUserData": userData}, nil
}

// BuildLoadPerUserData2 builds a LoadPerUserData2 request.
// Live quirk: binUserId must be a plain JSON string (not {"type":"binary"}).
func BuildLoadPerUserData2(userID int, binUserID string, vserverID int) (map[string]any, error) {
	if userID < 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-negative", errInvalidArg)
	}
	return map[string]any{
		"lUserId":    userID,
		"binUserId":  binUserID,
		"nVServerId": vserverID,
	}, nil
}

func BuildSavePerUserData2(userID int, binUserID string, vserverID int, userData map[string]any) (map[string]any, error) {
	if userID < 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-negative", errInvalidArg)
	}
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", errInvalidArg)
	}
	return map[string]any{
		"lUserId":    userID,
		"binUserId":  binUserID,
		"nVServerId": vserverID,
		"pUserData":  userData,
	}, nil
}

func DecodeCurrentUser(body []byte) (CurrentUser, error) {
	var wire struct {
		OK     bool `json:"PxgRetVal"`
		UserID int  `json:"lUserId"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return CurrentUser{}, err
	}
	return CurrentUser{OK: wire.OK, UserID: wire.UserID}, nil
}

func DecodeCurrentUserDetails(body []byte) (CurrentUserDetails, error) {
	var wire struct {
		Type        int     `json:"nType"`
		UserID      int     `json:"lUserId"`
		SystemID    *string `json:"binSystemId"`
		DisplayName string  `json:"wstrDisplayName"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return CurrentUserDetails{}, err
	}
	return CurrentUserDetails{
		Type:        wire.Type,
		UserID:      wire.UserID,
		SystemID:    wire.SystemID,
		DisplayName: wire.DisplayName,
	}, nil
}

// PasswordChangeRequest holds arguments for SecurityPolicy.ChangeUserPassword.
// Password fields are excluded from JSON marshaling and formatted output.
type PasswordChangeRequest struct {
	UserID      int
	OldPassword string `json:"-"`
	NewPassword string `json:"-"`
}

// UserCredentials wraps sensitive user attributes when creating or updating a user.
type UserCredentials struct {
	Name        string
	Password    string `json:"-"`
	Description string
	FullName    string
	Email       string
	Phone       string
	Enabled     bool
}

func BuildAddUser(user UserCredentials) (map[string]any, error) {
	if strings.TrimSpace(user.Name) == "" {
		return nil, fmt.Errorf("%w: user name is required", errInvalidArg)
	}
	pUser := map[string]any{
		AttrUserName:        user.Name,
		AttrUserFullName:    user.FullName,
		AttrUserDescription: user.Description,
		AttrUserMail:        user.Email,
		AttrUserPhone:       user.Phone,
		AttrUserEnabled:     user.Enabled,
	}
	if user.Password != "" {
		pUser["KLSPL_USER_PASSWORD"] = user.Password
	}
	return map[string]any{"pUser": pUser}, nil
}

func BuildAddUserToSetupAllowedList(trusteeID int64, add bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId": trusteeID,
		"bAdd":        add,
	}, nil
}

func BuildChangeUserPassword(req PasswordChangeRequest) (map[string]any, error) {
	if req.UserID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", errInvalidArg)
	}
	if req.NewPassword == "" {
		return nil, fmt.Errorf("%w: new password is required", errInvalidArg)
	}
	return map[string]any{
		"lUserId":         req.UserID,
		"wstrOldPassword": req.OldPassword,
		"wstrNewPassword": req.NewPassword,
	}, nil
}

func BuildDeleteUser(userID int) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", errInvalidArg)
	}
	return map[string]any{"lUserId": userID}, nil
}

// BuildGetUsers constructs a SecurityPolicy.GetUsers request.
// Live quirk: lUserId must be non-zero (-1 for all users); lVsId=-1 duplicates rows on KSC 17.
func BuildGetUsers(userID, vserverID int) (map[string]any, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: lUserId must be non-zero (use -1 for all users)", errInvalidArg)
	}
	return map[string]any{
		"lUserId": userID,
		"lVsId":   vserverID,
	}, nil
}

func BuildUpdateUser(userID int, user map[string]any) (map[string]any, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: lUserId must be positive", errInvalidArg)
	}
	if user == nil {
		return nil, fmt.Errorf("%w: pUser is required", errInvalidArg)
	}
	return map[string]any{"lUserId": userID, "pUser": user}, nil
}

func DecodeUsers(raw jsontext.Value) ([]UserInfo, error) {
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]UserInfo, 0, len(items))
	for _, item := range items {
		unwrapped, err := accessUnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		u := UserInfo{
			ID:              accessReadInt64(m[AttrUserID]),
			Name:            accessReadString(m[AttrUserName]),
			FullName:        accessReadString(m[AttrUserFullName]),
			Description:     accessReadString(m[AttrUserDescription]),
			Email:           accessReadString(m[AttrUserMail]),
			Phone:           accessReadString(m[AttrUserPhone]),
			Enabled:         accessReadBool(m[AttrUserEnabled]),
			Service:         accessReadBool(m[AttrUserService]),
			UIS:             accessReadBool(m[AttrUserUIS]),
			PwdForceChange:  accessReadBool(m[AttrUserPwdForceChange]),
			PwdStartTime:    accessReadDateTime(m[AttrUserPwdStartTime]),
			RequestPassword: accessReadBool(m[AttrUserRequestPassword]),
		}
		out = append(out, u)
	}
	return out, nil
}

func (r PasswordChangeRequest) String() string {
	return fmt.Sprintf("PasswordChangeRequest{UserID:%d OldPassword:%s NewPassword:%s}", r.UserID, redacted, redacted)
}

func (r PasswordChangeRequest) GoString() string { return r.String() }

func (u UserCredentials) String() string {
	return fmt.Sprintf("UserCredentials{Name:%q Password:%s Enabled:%t}", u.Name, redacted, u.Enabled)
}

func (u UserCredentials) GoString() string { return u.String() }
