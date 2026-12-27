package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (a *AppControl) CategoriesModificationCounter(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetFileCatModCounter, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCategoriesModificationCounter(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get categories modification counter", err)
	}
	return out, nil
}

func (a *AppControl) CategoriesSyncID(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetFileCatSyncID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFileCategorizerSyncID(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get file categorizer sync ID", err)
	}
	return out, nil
}

func (a *AppControl) CategoryRefPolicies(ctx context.Context, catID int) ([]int64, error) {
	var out []int64
	err := a.client.runExtOp(ctx, OpGetFileCatRefPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFileCategoryRefPolicies(ctx, b, catID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get category referencing policies", err)
	}
	return out, nil
}

func (a *AppControl) DeleteCategory(ctx context.Context, catID int) error {
	return a.client.runExtOp(ctx, OpDeleteFileCategory, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteFileCategory(ctx, b, catID)
	})
}

// --- W7 Mobile Devices ---

func (a *AppControl) AdSecManagerApproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpAdSecManagerApproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AdSecManagerApproveDetect(ctx, b, params)
	})
}

func (a *AppControl) AdSecManagerDisproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpAdSecManagerDisproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AdSecManagerDisproveDetect(ctx, b, params)
	})
}

func (a *AppControl) AppCtrlGetExeFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpAppCtrlApiGetExeFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AppCtrlGetExeFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AppCtrlGetExeFileInfo", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2CreateCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2CreateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2CreateCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2CreateCategory", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetCategory, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetCategory", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetCategoryByUUIDGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetCategoryByUUID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetCategoryByUUID(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetCategoryByUUID", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2UpdateCategoryGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2UpdateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2UpdateCategory(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2ForceCategoryUpdateGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2ForceCategoryUpdate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2ForceCategoryUpdate(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2DoStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2DoStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2DoStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DoStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DoStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2DoTestStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2DoTestStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2DoTestStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoTestStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2DoTestStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DoTestStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DoTestStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2FinishStaticAnalysisGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2FinishStaticAnalysis, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2FinishStaticAnalysis(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2GetSerializedCategoryBodyGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetSerializedCategoryBody, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetSerializedCategoryBody(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetSerializedCategoryBody", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetSerializedCategoryBody2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetSerializedCategoryBody2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetSerializedCategoryBody2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetSerializedCategoryBody2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFileMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetFileMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFileMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFileMetadata", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFilesMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetFilesMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFilesMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFilesMetadata", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFilesMetadataFromMSIGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2GetFilesMetadataFromMSI, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFilesMetadataFromMSI(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFilesMetadataFromMSI", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2CancelFileMetadataOperationsGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpFileCategorizer2CancelFileMetadataOperations, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2CancelFileMetadataOperations(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2AddExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2AddExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2AddExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2AddExpressions", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2UpdateExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2UpdateExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2UpdateExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2UpdateExpressions", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2DeleteExpressionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpFileCategorizer2DeleteExpression, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DeleteExpression(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DeleteExpression", err)
	}
	return out, nil
}
