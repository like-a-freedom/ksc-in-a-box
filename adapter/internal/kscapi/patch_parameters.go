package kscapi

import "errors"

const (
	MethodPatchParametersGetTemplate    = "/api/v1.0/PatchParameters.GetTemplate"
	MethodPatchParametersSetValues      = "/api/v1.0/PatchParameters.SetValues"
	MethodPatchParametersGetValues      = "/api/v1.0/PatchParameters.GetValues"
	MethodPatchParametersSetValuesByPkg = "/api/v1.0/PatchParameters.SetValuesByPkg"
	MethodPatchParametersGetValuesByPkg = "/api/v1.0/PatchParameters.GetValuesByPkg"
)

// --- PatchParameters (5) ---

func BuildPatchParametersKeyRequest(patchID int64, locID int) (map[string]any, error) {
	if err := deliveryRequirePositive("patchID", patchID); err != nil {
		return nil, err
	}
	if locID <= 0 {
		return nil, errors.New("kscapi: delivery locID must be positive")
	}
	return map[string]any{"patchID": patchID, "locID": locID}, nil
}

func BuildPatchParametersSetValuesRequest(patchID int64, locID int, values map[string]any) (map[string]any, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	req["parsValues"] = deliveryEnsureMap(values)
	return req, nil
}

// BuildPatchParametersByPkgRequest emits lowercase "packageId". Live KSC 17.0.0.3992
// rejects "packageID" with KLSTD 1187 (Bad parameter "packageID").
func BuildPatchParametersByPkgRequest(packageID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("packageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{"packageId": packageID}, nil
}

func BuildPatchParametersSetValuesByPkgRequest(packageID int64, values map[string]any) (map[string]any, error) {
	req, err := BuildPatchParametersByPkgRequest(packageID)
	if err != nil {
		return nil, err
	}
	req["parsValues"] = deliveryEnsureMap(values)
	return req, nil
}
