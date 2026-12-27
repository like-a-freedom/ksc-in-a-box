package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

// Public aliases for W2 closure types (httpapi must not import kscapi).
type (
	TaskHistoryRequest         = kscapi.TaskHistoryRequest
	UpdateCredPasswordsRequest = kscapi.UpdateCredPasswordsRequest
	CredUpdateAction           = kscapi.CredUpdateAction
)
