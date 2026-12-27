package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
)

const (
	MethodFileCatCreateCategory            = "/api/v1.0/FileCategorizer2.CreateCategory"
	MethodFileCatGetCategory               = "/api/v1.0/FileCategorizer2.GetCategory"
	MethodFileCatGetCategoryByUUID         = "/api/v1.0/FileCategorizer2.GetCategoryByUUID"
	MethodFileCatUpdateCategory            = "/api/v1.0/FileCategorizer2.UpdateCategory"
	MethodFileCatDeleteCategory            = "/api/v1.0/FileCategorizer2.DeleteCategory"
	MethodFileCatForceCategoryUpdate       = "/api/v1.0/FileCategorizer2.ForceCategoryUpdate"
	MethodFileCatDoStaticAnalysisAsync     = "/api/v1.0/FileCategorizer2.DoStaticAnalysisAsync"
	MethodFileCatDoStaticAnalysisAsync2    = "/api/v1.0/FileCategorizer2.DoStaticAnalysisAsync2"
	MethodFileCatDoTestStaticAnalysisAsync = "/api/v1.0/FileCategorizer2.DoTestStaticAnalysisAsync"
	MethodFileCatDoTestStaticAnalysis2     = "/api/v1.0/FileCategorizer2.DoTestStaticAnalysisAsync2"
	MethodFileCatFinishStaticAnalysis      = "/api/v1.0/FileCategorizer2.FinishStaticAnalysis"
	MethodFileCatGetSerializedBody         = "/api/v1.0/FileCategorizer2.GetSerializedCategoryBody"
	MethodFileCatGetSerializedBody2        = "/api/v1.0/FileCategorizer2.GetSerializedCategoryBody2"
	MethodFileCatGetModCounter             = "/api/v1.0/FileCategorizer2.GetCategoriesModificationCounter"
	MethodFileCatGetSyncId                 = "/api/v1.0/FileCategorizer2.GetSyncId"
	MethodFileCatGetRefPolicies            = "/api/v1.0/FileCategorizer2.GetRefPolicies"
	MethodFileCatInitFileUpload            = "/api/v1.0/FileCategorizer2.InitFileUpload"
	MethodFileCatCancelFileUpload          = "/api/v1.0/FileCategorizer2.CancelFileUpload"
	MethodFileCatGetFileMetadata           = "/api/v1.0/FileCategorizer2.GetFileMetadata"
	MethodFileCatGetFilesMetadata          = "/api/v1.0/FileCategorizer2.GetFilesMetadata"
	MethodFileCatGetFilesMetadataFromMSI   = "/api/v1.0/FileCategorizer2.GetFilesMetadataFromMSI"
	MethodFileCatCancelFileMetadataOps     = "/api/v1.0/FileCategorizer2.CancelFileMetadataOperations"
	MethodFileCatAddExpressions            = "/api/v1.0/FileCategorizer2.AddExpressions"
	MethodFileCatUpdateExpressions         = "/api/v1.0/FileCategorizer2.UpdateExpressions"
	MethodFileCatDeleteExpression          = "/api/v1.0/FileCategorizer2.DeleteExpression"
)

func BuildFileCatByID(categoryID int) (map[string]any, error) {
	if categoryID <= 0 {
		return nil, fmt.Errorf("%w: nCategoryId must be positive", errInvalidArg)
	}
	return map[string]any{"nCategoryId": categoryID}, nil
}

// BuildFileCatByUUID encodes pCategoryUUID as a raw base64 string (not a params wrapper).
func BuildFileCatByUUID(uuid [16]byte) map[string]any {
	return map[string]any{"pCategoryUUID": base64.StdEncoding.EncodeToString(uuid[:])}
}

func BuildFileCatGetRefPolicies(catID int) (map[string]any, error) {
	if catID <= 0 {
		return nil, fmt.Errorf("%w: nCatId must be positive", errInvalidArg)
	}
	return map[string]any{"nCatId": catID}, nil
}

// DecodeFileCatRefPoliciesRaw decodes FileCategorizer2.GetRefPolicies raw response.
func DecodeFileCatRefPoliciesRaw(body []byte) ([]int64, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, ErrMalformedResponse
	}
	pm, err := serverUnwrapParams(m["pPolicies"])
	if err != nil {
		return nil, err
	}
	if pm == nil {
		return nil, nil
	}
	rawArr, ok := pm["RefPolicies"]
	if !ok || rawArr.Kind() == 'n' {
		return nil, nil
	}
	var ids []int64
	if err := json.Unmarshal(rawArr, &ids); err != nil {
		return nil, ErrMalformedResponse
	}
	return ids, nil
}
