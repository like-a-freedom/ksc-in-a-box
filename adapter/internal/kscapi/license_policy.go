package kscapi

import "fmt"

const (
	MethodLicensePolicyIsLimitedMode       = "/api/v1.0/LicensePolicy.IsLimitedMode"
	MethodLicensePolicyGetTotalLicenseCnt  = "/api/v1.0/LicensePolicy.GetTotalLicenseCount"
	MethodLicensePolicyGetFreeLicenseCount = "/api/v1.0/LicensePolicy.GetFreeLicenseCount"
)

// --- LicensePolicy (3) ---

// IsValidLicenseFunctionality checks whether nFunctionality is accepted by
// KSC Linux 17.0.0.3992 (probed 0..10: 1, 2, 4, 5 succeed; others return KLSTD 1187).
func IsValidLicenseFunctionality(n uint32) bool {
	switch n {
	case 1, 2, 4, 5:
		return true
	default:
		return false
	}
}

func BuildLicensePolicyRequest(n uint32) (map[string]any, error) {
	if !IsValidLicenseFunctionality(n) {
		return nil, fmt.Errorf("kscapi: delivery unsupported nFunctionality %d", n)
	}
	return map[string]any{"nFunctionality": n}, nil
}
