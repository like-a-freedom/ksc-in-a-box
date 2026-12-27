package kscapi

const (
	MethodAKPatchesApprovePatch = "/api/v1.0/AKPatches.ApprovePatch"
	MethodAKPatchesForbidPatch  = "/api/v1.0/AKPatches.ForbidPatch"
)

// --- AKPatches (2) & IVapmSrvService (1) ---

func BuildAKPatchDecisionRequest(patchID string, options map[string]any) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("szwPatchId", patchID); err != nil {
		return nil, err
	}
	return map[string]any{"szwPatchId": patchID, "parOptions": deliveryEnsureMap(options)}, nil
}
