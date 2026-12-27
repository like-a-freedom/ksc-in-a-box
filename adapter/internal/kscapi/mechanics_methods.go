package kscapi

// KSC OpenAPI v1.0 method paths for the remaining internal mechanics
// methods listed in adapter/docs/coverage-manifest.json. These constants
// record the documented method paths without adding them to the transport
// allowlist or changing runtime behavior.
const (
	// DataProtectionApi (7)
	MethodDataProtectionProtectDataForHost         = "/api/v1.0/DataProtectionApi.ProtectDataForHost"
	MethodDataProtectionProtectDataGlobally        = "/api/v1.0/DataProtectionApi.ProtectDataGlobally"
	MethodDataProtectionCheckPasswordSplPpc        = "/api/v1.0/DataProtectionApi.CheckPasswordSplPpc"
	MethodDataProtectionProtectUtf8StringForHost   = "/api/v1.0/DataProtectionApi.ProtectUtf8StringForHost"
	MethodDataProtectionProtectUtf8StringGlobally  = "/api/v1.0/DataProtectionApi.ProtectUtf8StringGlobally"
	MethodDataProtectionProtectUtf16StringForHost  = "/api/v1.0/DataProtectionApi.ProtectUtf16StringForHost"
	MethodDataProtectionProtectUtf16StringGlobally = "/api/v1.0/DataProtectionApi.ProtectUtf16StringGlobally"

	// Limits (1)
	MethodLimitsGetLimits = "/api/v1.0/Limits.GetLimits"

	// Session (3)
	MethodSessionPing        = "/api/v1.0/Session.Ping"
	MethodSessionCreateToken = "/api/v1.0/Session.CreateToken"
	MethodSessionCreateBlob  = "/api/v1.0/Session.CreateBlob"

	// SrvView async iterator helpers (3)
	MethodSrvViewResetIteratorAsync        = "/api/v1.0/SrvView.ResetIteratorAsync"
	MethodSrvViewResetIteratorAsyncGetData = "/api/v1.0/SrvView.ResetIteratorAsyncGetData"
	MethodSrvViewResetIteratorAsyncCancel  = "/api/v1.0/SrvView.ResetIteratorAsyncCancel"
)
