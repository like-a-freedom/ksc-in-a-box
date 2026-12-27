package kscapi

import (
	"context"
)

// GetHostTags reads tags for a verified existing host GUID.
// Callers MUST verify host existence via GetHostInfo/FindHosts first;
// live KSC Linux 17.0.0.3992 returns KLSTD 1198 assertion failure on unknown GUIDs.
func (c *Client) GetHostTags(ctx context.Context, budget *Budget, hostID string) ([]HostTag, error) {
	req, err := BuildGetHostTagsRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []HostTag
	err = c.CallEnvelope(ctx, budget, MethodGetHostTags, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

// GetHostsTags reads tags for verified existing host GUIDs.
// CRITICAL: Callers MUST verify every host ID exists before calling this method;
// live KSC Linux 17.0.0.3992 crashes kladminserver_srv on a nonexistent GUID.
func (c *Client) GetHostsTags(ctx context.Context, budget *Budget, hostIDs []string) ([]HostTagEntry, error) {
	if len(hostIDs) == 0 {
		return []HostTagEntry{}, nil
	}
	req, err := BuildGetHostsTagsRequest(hostIDs)
	if err != nil {
		return nil, err
	}
	var out []HostTagEntry
	err = c.CallEnvelope(ctx, budget, MethodGetHostsTags, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeHostsTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListAllTags(ctx context.Context, budget *Budget, listID ListTagID, includeVS *bool) ([]string, error) {
	path, err := listID.GetAllTagsPath()
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, path, BuildListGetAllTagsRequest(includeVS), func(env Envelope) error {
		var derr error
		out, derr = DecodeListAllTags(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListAddTag(ctx context.Context, budget *Budget, listID ListTagID, tag string) error {
	path, err := listID.AddTagPath()
	if err != nil {
		return err
	}
	req, err := BuildListAddTagRequest(tag)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListRenameTag(ctx context.Context, budget *Budget, listID ListTagID, oldTag, newTag string) error {
	path, err := listID.RenameTagPath()
	if err != nil {
		return err
	}
	req, err := BuildListRenameTagRequest(oldTag, newTag)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListDeleteTags(ctx context.Context, budget *Budget, listID ListTagID, tags []string) error {
	path, err := listID.DeleteTags2Path()
	if err != nil {
		return err
	}
	req, err := BuildListDeleteTags2Request(tags)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}

func (c *Client) ListGetTags(ctx context.Context, budget *Budget, listID ListTagID, stringIDs []string, intIDs []int) ([]ListItemTags, error) {
	path, err := listID.GetTagsPath()
	if err != nil {
		return nil, err
	}
	var req map[string]any
	if listID == ListTagHosts {
		if len(intIDs) != 0 {
			return nil, ErrMalformedResponse
		}
		req, err = BuildListGetTagsStringRequest(stringIDs)
	} else {
		if len(stringIDs) != 0 {
			return nil, ErrMalformedResponse
		}
		req, err = BuildListGetTagsIntRequest(intIDs)
	}
	if err != nil {
		return nil, err
	}
	var out []ListItemTags
	err = c.CallEnvelope(ctx, budget, path, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeListTags(listID, env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListSetTags(ctx context.Context, budget *Budget, listID ListTagID, items []ListItemTagMutation, fullReplace bool) error {
	path, err := listID.SetTagsPath()
	if err != nil {
		return err
	}
	req, err := BuildListSetTagsRequest(listID, items, fullReplace)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, path, req)
}
