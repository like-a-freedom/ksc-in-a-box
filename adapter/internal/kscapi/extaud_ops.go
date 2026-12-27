package kscapi

import "context"

func (c *Client) GetExtAudRevision(ctx context.Context, budget *Budget, objID int64, objType ExtAudObjectType, revision int64) (ExtAudRevision, error) {
	req, err := BuildExtAudGetRevisionRequest(objID, objType, revision)
	if err != nil {
		return ExtAudRevision{}, err
	}
	var out ExtAudRevision
	err = c.CallRaw(ctx, budget, MethodExtAudGetRevision, req, func(body []byte) error {
		var derr error
		out, derr = DecodeExtAudGetRevisionResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) UpdateExtAudRevisionDesc(ctx context.Context, budget *Budget, objID int64, objType ExtAudObjectType, revision int64, description string) error {
	req, err := BuildExtAudUpdateRevisionDescRequest(objID, objType, revision, description)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodExtAudUpdateRevisionDesc, req)
}

func (c *Client) FinalDeleteExtAud(ctx context.Context, budget *Budget, objects []ExtAudObjectRef) error {
	req, err := BuildExtAudFinalDeleteRequest(objects)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodExtAudFinalDelete, req)
}
