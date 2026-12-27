package kscapi

import (
	jsontext "encoding/json/jsontext"
	"errors"
)

const (
	MethodInvLicGetProducts   = "/api/v1.0/InvLicenseProducts.GetLicenseProducts"
	MethodInvLicAddProduct    = "/api/v1.0/InvLicenseProducts.AddLicenseProduct"
	MethodInvLicUpdateProduct = "/api/v1.0/InvLicenseProducts.UpdateLicenseProduct"
	MethodInvLicDeleteProduct = "/api/v1.0/InvLicenseProducts.DeleteLicenseProduct"
	MethodInvLicAddKey        = "/api/v1.0/InvLicenseProducts.AddLicenseKey"
	MethodInvLicUpdateKey     = "/api/v1.0/InvLicenseProducts.UpdateLicenseKey"
	MethodInvLicDeleteKey     = "/api/v1.0/InvLicenseProducts.DeleteLicenseKey"
	AttrInvLicProductsArray   = "KLINVLIC_LIC_PRODUCTS_ARRAY"
)

// --- InvLicenseProducts (7) ---

func BuildInvLicGetProductsRequest(params map[string]any) map[string]any {
	return map[string]any{"pParams": deliveryEnsureMap(params)}
}

func BuildInvLicProductRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, errors.New("kscapi: delivery pLicProdData must not be empty")
	}
	return map[string]any{"pLicProdData": data}, nil
}

func BuildInvLicUpdateProductRequest(id int64, data map[string]any) (map[string]any, error) {
	if err := deliveryRequirePositive("nLicProdId", id); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("kscapi: delivery pLicProdData must not be empty")
	}
	return map[string]any{"nLicProdId": id, "pLicProdData": data}, nil
}

func BuildInvLicDeleteProductRequest(id int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nLicProdId", id); err != nil {
		return nil, err
	}
	return map[string]any{"nLicProdId": id}, nil
}

func BuildInvLicDeleteKeyRequest(id int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nLicKeyId", id); err != nil {
		return nil, err
	}
	return map[string]any{"nLicKeyId": id}, nil
}

func DecodeInvLicenseProducts(env Envelope) ([]map[string]jsontext.Value, error) {
	m, err := deliveryDecodeParamsMap(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, nil
	}
	return deliveryDecodeParamsSlice(m[AttrInvLicProductsArray])
}
