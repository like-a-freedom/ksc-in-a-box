package kscapi

// KSC OpenAPI v1.0 method paths for the remaining W0 internal mechanics
// methods listed in adapter/docs/coverage-manifest.json. These constants
// record the documented method paths without adding them to the transport
// allowlist or changing runtime behavior.
const (
	// DataProtectionApi (7)
	W0MethodDataProtectionProtectDataForHost         = "/api/v1.0/DataProtectionApi.ProtectDataForHost"
	W0MethodDataProtectionProtectDataGlobally        = "/api/v1.0/DataProtectionApi.ProtectDataGlobally"
	W0MethodDataProtectionCheckPasswordSplPpc        = "/api/v1.0/DataProtectionApi.CheckPasswordSplPpc"
	W0MethodDataProtectionProtectUtf8StringForHost   = "/api/v1.0/DataProtectionApi.ProtectUtf8StringForHost"
	W0MethodDataProtectionProtectUtf8StringGlobally  = "/api/v1.0/DataProtectionApi.ProtectUtf8StringGlobally"
	W0MethodDataProtectionProtectUtf16StringForHost  = "/api/v1.0/DataProtectionApi.ProtectUtf16StringForHost"
	W0MethodDataProtectionProtectUtf16StringGlobally = "/api/v1.0/DataProtectionApi.ProtectUtf16StringGlobally"

	// Limits (1)
	W0MethodLimitsGetLimits = "/api/v1.0/Limits.GetLimits"

	// Session (3)
	W0MethodSessionPing        = "/api/v1.0/Session.Ping"
	W0MethodSessionCreateToken = "/api/v1.0/Session.CreateToken"
	W0MethodSessionCreateBlob  = "/api/v1.0/Session.CreateBlob"

	// SrvView async iterator helpers (3)
	W0MethodSrvViewResetIteratorAsync        = "/api/v1.0/SrvView.ResetIteratorAsync"
	W0MethodSrvViewResetIteratorAsyncGetData = "/api/v1.0/SrvView.ResetIteratorAsyncGetData"
	W0MethodSrvViewResetIteratorAsyncCancel  = "/api/v1.0/SrvView.ResetIteratorAsyncCancel"
)
