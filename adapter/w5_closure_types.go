package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

// Public aliases for W5 closure types (httpapi must not import kscapi).
type (
	RemovePackage2Result    = kscapi.RemovePackage2Result
	PackageLicenseKeyResult = kscapi.PackageLicenseKeyResult
	VapmDownloadPatchResult = kscapi.VapmDownloadPatchResult
	VapmEulaParams          = kscapi.VapmEulaParams
	HostProductKeys         = kscapi.HostProductKeys
	LicenseEnumResponse     = kscapi.LicenseEnumResponse
)
