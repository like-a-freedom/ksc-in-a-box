package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

// Public aliases for W6 closure types (httpapi must not import kscapi).
type (
	ObjectAcl             = kscapi.ObjectAcl
	AccessorHandle        = kscapi.AccessorHandle
	UserCredentials       = kscapi.UserCredentials
	PasswordChangeRequest = kscapi.PasswordChangeRequest
	TotpGlobalConfig      = kscapi.TotpGlobalConfig
	TotpCheckRequest      = kscapi.TotpCheckRequest
	ServerRegistration    = kscapi.ServerRegistration
	VServerStatistic      = kscapi.VServerStatistic
)
