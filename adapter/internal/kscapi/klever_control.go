package kscapi

import "errors"

const (
	MethodKLEVerChangeCreatePackage           = "/api/v1.0/KLEVerControl.ChangeCreatePackage"
	MethodKLEVerDownloadDistributiveAsync     = "/api/v1.0/KLEVerControl.DownloadDistributiveAsync"
	MethodKLEVerCancelDownloadDistributive    = "/api/v1.0/KLEVerControl.CancelDownloadDistributive"
	MethodKLEVerGetDownloadDistributiveResult = "/api/v1.0/KLEVerControl.GetDownloadDistributiveResult"
)

// --- KLEVerControl (4) ---

func BuildChangeCreatePackageRequest(toCreate, notToCreate []int64, params map[string]any) map[string]any {
	return map[string]any{
		"vecDistribLocIdsToCreate":    deliveryEnsureInt64s(toCreate),
		"vecDistribLocIdsNotToCreate": deliveryEnsureInt64s(notToCreate),
		"parParams":                   deliveryEnsureMap(params),
	}
}

func BuildDownloadDistributiveAsyncRequest(distribLocID int, extendedSettings map[string]any) (map[string]any, error) {
	if distribLocID <= 0 {
		return nil, errors.New("kscapi: delivery lDistribLocId must be positive")
	}
	return map[string]any{
		"lDistribLocId":     distribLocID,
		"pExtendedSettings": deliveryEnsureMap(extendedSettings),
	}, nil
}

func BuildCancelDownloadDistributiveRequest(requestID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

func DecodeDownloadDistributiveResult(body []byte) (string, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return "", err
	}
	path, _, err := deliveryOptString(obj["wstrDownloadPath"])
	if err != nil {
		return "", ErrMalformedResponse
	}
	return path, nil
}
