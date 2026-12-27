package kscapi

const (
	MethodUpdCompsUpdateAsync = "/api/v1.0/UpdComps.UpdateAsync"
	MethodUpdCompsAsyncUpdate = "/api/v1.0/UpdComps.AsyncUpdate"
	MethodUpdCompsStop        = "/api/v1.0/UpdComps.Stop"
)

// --- UpdComps (3) ---

func BuildUpdCompsUpdateAsyncRequest(params map[string]any, requestID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wsRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"pParams": deliveryEnsureMap(params), "wsRequestId": requestID}, nil
}

func BuildUpdCompsAsyncUpdateRequest(params map[string]any) map[string]any {
	return map[string]any{"pParams": deliveryEnsureMap(params)}
}

func BuildUpdCompsStopRequest(requestID string, wait bool) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wsRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wsRequestId": requestID, "bWait": wait}, nil
}
