package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

// Public aliases for W6 closure types (httpapi must not import kscapi).
type (
	W6ObjectAcl             = kscapi.W6ObjectAcl
	W6AccessorHandle        = kscapi.W6AccessorHandle
	W6UserCredentials       = kscapi.W6UserCredentials
	W6PasswordChangeRequest = kscapi.W6PasswordChangeRequest
	W6TotpGlobalConfig      = kscapi.W6TotpGlobalConfig
	W6TotpCheckRequest      = kscapi.W6TotpCheckRequest
	W6ServerRegistration    = kscapi.W6ServerRegistration
	W6VServerStatistic      = kscapi.W6VServerStatistic
)
