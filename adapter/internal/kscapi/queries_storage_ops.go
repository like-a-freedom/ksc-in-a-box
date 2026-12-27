package kscapi

import "context"

func (c *Client) GetQuery(ctx context.Context, budget *Budget, id int) (QueryRecord, error) {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return QueryRecord{}, err
	}
	var out QueryRecord
	err = c.CallEnvelope(ctx, budget, MethodQueriesGet, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeQueryEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteQuery(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodQueriesDelete, req)
}

func (c *Client) ListQueryIDs(ctx context.Context, budget *Budget, qType QueryType) ([]int, error) {
	req, err := BuildQueriesByTypeRequest(qType)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallEnvelope(ctx, budget, MethodQueriesGetIds, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64SliceEnvelope(env)
		return derr
	})
	if err != nil {
		return nil, err
	}
	ids := make([]int, len(out))
	for i, v := range out {
		ids[i] = int(v)
	}
	return ids, nil
}

func (c *Client) ListQueriesByType(ctx context.Context, budget *Budget, qType QueryType) ([]QueryRecord, error) {
	req, err := BuildQueriesByTypeRequest(qType)
	if err != nil {
		return nil, err
	}
	var out []QueryRecord
	err = c.CallEnvelope(ctx, budget, MethodQueriesGetList, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeQueriesListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddQuery(ctx context.Context, budget *Budget, qType QueryType, data map[string]any) (int, error) {
	req, err := BuildAddQueryRequest(qType, data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodQueriesAdd, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateQuery(ctx context.Context, budget *Budget, id int, data map[string]any) error {
	req, err := BuildUpdateQueryRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodQueriesUpdate, req)
}

func (c *Client) ExportQuery(ctx context.Context, budget *Budget, id int) ([]byte, error) {
	req, err := BuildQueryByIDRequest(id)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodQueriesExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBase64Envelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ImportQuery(ctx context.Context, budget *Budget, requiredType QueryType, data []byte) (int, error) {
	req, err := BuildImportQueryRequest(requiredType, data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodQueriesImport, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}
