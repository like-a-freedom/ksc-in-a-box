package kscapi

import "context"

func (c *Client) DeleteIncident(ctx context.Context, budget *Budget, id int) error {
	req, err := BuildDeleteIncidentRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostGroupDeleteIncident, req)
}

func (c *Client) FindIncidents(ctx context.Context, budget *Budget, filter string, fields []string, order []EventOrderField, lifetimeSec int) (IncidentSearchResult, error) {
	req, err := BuildFindIncidentsRequest(filter, fields, order, lifetimeSec)
	if err != nil {
		return IncidentSearchResult{}, err
	}
	var out IncidentSearchResult
	err = c.CallRaw(ctx, budget, MethodHostGroupFindIncidents, req, func(body []byte) error {
		var derr error
		out, derr = DecodeFindIncidentsResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) AddIncident(ctx context.Context, budget *Budget, data map[string]any) (int, error) {
	req, err := BuildAddIncidentRequest(data)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodHostGroupAddIncident, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateIncident(ctx context.Context, budget *Budget, id int, data map[string]any) error {
	req, err := BuildUpdateIncidentRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostGroupUpdateIncident, req)
}
