package kscapi

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// ErrGroupNotEmpty is returned when KSC rejects deleting a group that still has
// child groups or devices (observed KLBLAG_ERROR_CODE 1219 on KSC 17.0.0.3992).
var ErrGroupNotEmpty = errors.New("kscapi: group is not empty")

// GroupDetails holds the live-verified HostGroup.GetGroupInfoEx and FindGroups fields.
type GroupDetails struct {
	ID              int
	ParentID        int
	Name            string
	CreationDate    *time.Time
	LastUpdate      *time.Time
	ChildGroupCount *int
	ChildHostCount  *int
}

// GroupSearchResult holds bounded direct-child group results and cleanup outcome.
type GroupSearchResult struct {
	Rows       []GroupDetails
	Exhausted  bool
	CleanupErr error
}

var groupDetailAttrs = []string{
	"id",
	AttrGroupParentID,
	AttrGroupName,
	AttrGroupCreated,
	AttrGroupUpdated,
	AttrGroupChildGrp,
	AttrGroupChildHst,
}

// GetGroupDetails reads full verified metadata for one group ID.
func (c *Client) GetGroupDetails(ctx context.Context, budget *Budget, traceID [16]byte, groupID int) (GroupDetails, error) {
	if groupID < 0 {
		return GroupDetails{}, transportErr(MethodGetGroupInfoEx, "validation", true, ErrMalformedResponse)
	}
	var out GroupDetails
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method: MethodGetGroupInfoEx,
		payload: map[string]any{
			"nGroupId":       groupID,
			"pArrAttributes": groupDetailAttrs,
		},
		decode: func(env Envelope) error {
			var params map[string]jsontext.Value
			if err := json.Unmarshal(env.PxgRetVal, &params); err != nil || params == nil {
				return ErrMalformedResponse
			}
			det, err := decodeGroupDetails(params)
			if err != nil || det.ID != groupID {
				return ErrMalformedResponse
			}
			out = det
			return nil
		},
	})
	return out, err
}

// FindChildGroups lists direct child groups under parentID with bounded traversal
// and guaranteed ChunkAccessor release.
func (c *Client) FindChildGroups(ctx context.Context, budget *Budget, traceID [16]byte, parentID, rowsLimit, lifetimeSec int) (result GroupSearchResult, err error) {
	if parentID < 0 || rowsLimit <= 0 || lifetimeSec <= 0 || lifetimeSec > 7200 {
		return GroupSearchResult{}, transportErr(MethodFindGroups, "validation", true, ErrMalformedResponse)
	}
	if !budget.valid() {
		return GroupSearchResult{}, transportErr(MethodFindGroups, "budget", true, ErrInvalidBudget)
	}
	if !budget.CanAcquire() {
		return GroupSearchResult{}, transportErr(MethodFindGroups, "budget", true, ErrBudgetExceeded)
	}
	defer func() {
		if transportAuthKind(err) == AuthSessionExpired {
			c.discardSession()
		}
	}()
	payload := map[string]any{
		"wstrFilter":        fmt.Sprintf("(%s = %d)", AttrGroupParentID, parentID),
		"vecFieldsToReturn": groupDetailAttrs,
		"vecFieldsToOrder":  []any{},
		"pParams": map[string]any{
			ParamCurVSOnly:  true,
			ParamSlaveDepth: 0,
		},
		"lMaxLifeTime": lifetimeSec,
	}
	var found collection
	rpc, err := c.call(ctx, budget, traceID, rpcRequest{method: MethodFindGroups, payload: payload, decode: found.decode})
	if err != nil {
		if accessor, ok, _, decodeErr := decodeAttribute[string](rpc.envelope.Accessor); decodeErr == nil && ok {
			found.Accessor = accessor
		}
		var failure *TransportError
		if rpc.attempted && found.Accessor == "" && errors.As(err, &failure) && failure.PxgError == nil &&
			(failure.HTTPStatus == 0 || failure.HTTPStatus == 200 || failure.HTTPStatus >= 500) {
			found.Unconfirmed = true
		}
	}
	if found.Accessor != "" {
		defer func() { result.CleanupErr = c.releaseAccessor(ctx, budget, traceID, found.Accessor) }()
	} else if found.Unconfirmed {
		cleanupCtx, cancel := c.cleanupContext(ctx)
		defer cancel()
		closeErr := c.endSession(cleanupCtx, budget, traceID, c.sessionID, true)
		c.discardSession()
		result.CleanupErr = errors.Join(ErrUnconfirmedAccessor, closeErr)
	}
	if err != nil {
		return result, err
	}
	limit := min(found.Count, rowsLimit)
	result.Rows = make([]GroupDetails, 0, limit)
	for len(result.Rows) < limit {
		rows, chunkErr := c.getGroupChunk(ctx, budget, traceID, found.Accessor, len(result.Rows), limit-len(result.Rows))
		if chunkErr != nil || len(rows) == 0 {
			return result, chunkErr
		}
		result.Rows = append(result.Rows, rows...)
	}
	result.Exhausted = len(result.Rows) == found.Count
	return result, nil
}

func (c *Client) getGroupChunk(ctx context.Context, budget *Budget, traceID [16]byte, accessor string, start, count int) ([]GroupDetails, error) {
	var rows []GroupDetails
	_, err := c.doRPC(ctx, budget, traceID, rpcRequest{
		method: MethodGetItemsChunk, sessionID: c.sessionID, phase: "request", replayUnsafe: true,
		payload: map[string]any{"strAccessor": accessor, "nStart": start, "nCount": count},
		decode: func(env Envelope) error {
			actual, present, _, err := DecodePxgInt64(env.PxgRetVal)
			if err != nil || !present || actual < 0 || actual > int64(count) {
				return ErrMalformedResponse
			}
			var params struct {
				Rows jsontext.Value `json:"KLCSP_ITERATOR_ARRAY"`
			}
			if err := json.Unmarshal(env.Chunk, &params); err != nil {
				return ErrMalformedResponse
			}
			rows, err = decodeGroupRows(params.Rows, int(actual))
			return err
		},
	})
	if err != nil {
		return nil, err
	}
	c.lastUsedAt = c.cfg.Now()
	return rows, nil
}

// AddGroup creates a group under parentID. Note: live KSC 17.0.0.3992 returns
// the existing group ID when a group with the same name already exists under parentID.
func (c *Client) AddGroup(ctx context.Context, budget *Budget, traceID [16]byte, parentID int, name string) (int, error) {
	if parentID < 0 || strings.TrimSpace(name) == "" {
		return 0, transportErr(MethodAddGroup, "validation", true, ErrMalformedResponse)
	}
	var id int
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method: MethodAddGroup,
		payload: map[string]any{
			"pInfo": map[string]any{
				AttrGroupName:     name,
				AttrGroupParentID: parentID,
			},
		},
		decode: func(env Envelope) error {
			value, present, _, err := DecodePxgInt64(env.PxgRetVal)
			if err != nil || !present || value < 0 || value > math.MaxInt32 {
				return ErrMalformedResponse
			}
			id = int(value)
			return nil
		},
	})
	return id, err
}

// UpdateGroup renames a group using the live-verified nGroup parameter.
func (c *Client) UpdateGroup(ctx context.Context, budget *Budget, traceID [16]byte, groupID int, name string) error {
	if groupID < 0 || strings.TrimSpace(name) == "" {
		return transportErr(MethodUpdateGroup, "validation", true, ErrMalformedResponse)
	}
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodUpdateGroup,
		replayUnsafe: true,
		payload: map[string]any{
			"nGroup": groupID,
			"pInfo": map[string]any{
				AttrGroupName: name,
			},
		},
	})
	return err
}

// StartRemoveGroup initiates HostGroup.RemoveGroup and returns the action GUID
// and owning session ID so callers can release the ordinary gate before polling.
func (c *Client) StartRemoveGroup(ctx context.Context, budget *Budget, traceID [16]byte, groupID int) (actionGUID, sessionID string, err error) {
	if groupID < 0 {
		return "", "", transportErr(MethodRemoveGroup, "validation", true, ErrMalformedResponse)
	}
	_, err = c.call(ctx, budget, traceID, rpcRequest{
		method:       MethodRemoveGroup,
		replayUnsafe: true,
		payload: map[string]any{
			"nGroup": groupID,
			"nFlags": 1,
		},
		decode: func(env Envelope) error {
			guid, present, isNull, err := decodeAttribute[string](env.ActionGUID)
			if err != nil || !present || isNull || guid == "" {
				return ErrMalformedResponse
			}
			actionGUID = guid
			return nil
		},
	})
	if err != nil {
		return "", "", err
	}
	return actionGUID, c.sessionID, nil
}

// IsGroupNotEmptyState reports whether finalized RemoveGroup pStateData carries
// KSC KLBLAG_ERROR_CODE 1219 ("Directory not empty").
func IsGroupNotEmptyState(raw jsontext.Value) bool {
	return isGroupNotEmptyState(raw)
}

// RemoveGroup deletes an empty group using live-verified nGroup and nFlags=1,
// polling strActionGuid via runner. Non-empty groups return ErrGroupNotEmpty.
func (c *Client) RemoveGroup(ctx context.Context, budget *Budget, traceID [16]byte, runner *AsyncActionRunner, groupID int) error {
	if groupID < 0 || runner == nil {
		return transportErr(MethodRemoveGroup, "validation", true, ErrMalformedResponse)
	}
	actionGUID, sessionID, err := c.StartRemoveGroup(ctx, budget, traceID, groupID)
	if err != nil {
		return err
	}
	res, err := runner.Poll(ctx, sessionID, actionGUID, nil)
	if err != nil {
		return err
	}
	if res.Outcome == ActionSucceeded {
		return nil
	}
	if res.Outcome == ActionFailed {
		if isGroupNotEmptyState(res.StateData) {
			return ErrGroupNotEmpty
		}
		return fmt.Errorf("kscapi: remove group failed (action outcome %s)", res.Outcome)
	}
	return fmt.Errorf("kscapi: remove group outcome %s", res.Outcome)
}

func isGroupNotEmptyState(raw jsontext.Value) bool {
	if len(raw) == 0 {
		return false
	}
	var state struct {
		ErrorInfo struct {
			Value struct {
				Code int `json:"KLBLAG_ERROR_CODE"`
			} `json:"value"`
		} `json:"KLBLAG_ERROR_INFO"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return false
	}
	return state.ErrorInfo.Value.Code == 1219
}

func decodeGroupRows(raw jsontext.Value, count int) ([]GroupDetails, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if start, err := dec.ReadToken(); err != nil || start.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	rows := make([]GroupDetails, 0, count)
	for range count {
		var item struct {
			Type  string                    `json:"type"`
			Value map[string]jsontext.Value `json:"value"`
		}
		if err := json.UnmarshalDecode(dec, &item); err != nil || item.Type != "params" || item.Value == nil {
			return nil, ErrMalformedResponse
		}
		row, err := decodeGroupDetails(item.Value)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	if dec.PeekKind() != ']' {
		return nil, ErrMalformedResponse
	}
	return rows, nil
}

func decodeGroupDetails(params map[string]jsontext.Value) (GroupDetails, error) {
	id, err := optionalInt(params["id"])
	if err != nil || id == nil {
		return GroupDetails{}, ErrMalformedResponse
	}
	parentID, err := optionalInt(params[AttrGroupParentID])
	if err != nil || parentID == nil {
		return GroupDetails{}, ErrMalformedResponse
	}
	name, _, err := optionalString(params[AttrGroupName])
	if err != nil || name == nil {
		return GroupDetails{}, ErrMalformedResponse
	}
	det := GroupDetails{ID: *id, ParentID: *parentID, Name: *name}
	if det.CreationDate, _, err = optionalDateTime(params[AttrGroupCreated]); err != nil {
		return GroupDetails{}, err
	}
	if det.LastUpdate, _, err = optionalDateTime(params[AttrGroupUpdated]); err != nil {
		return GroupDetails{}, err
	}
	if det.ChildGroupCount, err = optionalInt(params[AttrGroupChildGrp]); err != nil {
		return GroupDetails{}, err
	}
	if det.ChildHostCount, err = optionalInt(params[AttrGroupChildHst]); err != nil {
		return GroupDetails{}, err
	}
	return det, nil
}
