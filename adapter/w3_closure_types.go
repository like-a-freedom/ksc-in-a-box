package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

// Public aliases for W3 closure types (httpapi must not import kscapi).
type (
	PolicyCreateInput = kscapi.PolicyCreateInput
	PolicyUpdateInput = kscapi.PolicyUpdateInput
	PolicyCopyOptions = kscapi.PolicyCopyOptions
	OutbreakPolicy    = kscapi.OutbreakPolicy
	ExtAudObjectType  = kscapi.ExtAudObjectType
	ExtAudObjectRef   = kscapi.ExtAudObjectRef
)

const (
	ExtAudObjectPolicy        = kscapi.ExtAudObjectPolicy
	ExtAudObjectTask          = kscapi.ExtAudObjectTask
	ExtAudObjectPackage       = kscapi.ExtAudObjectPackage
	ExtAudObjectServer        = kscapi.ExtAudObjectServer
	ExtAudObjectVirtualServer = kscapi.ExtAudObjectVirtualServer
	ExtAudObjectUser          = kscapi.ExtAudObjectUser
	ExtAudObjectSecurityGroup = kscapi.ExtAudObjectSecurityGroup
	ExtAudObjectAdminGroup    = kscapi.ExtAudObjectAdminGroup
)
