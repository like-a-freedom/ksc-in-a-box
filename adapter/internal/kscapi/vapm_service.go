package kscapi

import "errors"

const (
	MethodIVapmSetProductAutoUpdateState = "/api/v1.0/IVapmSrvService.SetProductAutoUpdateState"
)

func BuildSetProductAutoUpdateStateRequest(product map[string]any) (map[string]any, error) {
	if len(product) == 0 {
		return nil, errors.New("kscapi: delivery parProd must not be empty")
	}
	return map[string]any{"parProd": product}, nil
}
