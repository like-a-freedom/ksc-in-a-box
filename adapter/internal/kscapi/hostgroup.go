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

// GroupInfo is the small native projection needed by the adapter.
type GroupInfo struct {
	ID          int
	DisplayName string
}

func (c *Client) GroupIdGroups(ctx context.Context, budget *Budget, traceID [16]byte) (int, error) {
	return c.groupID(ctx, budget, traceID, MethodGroupIdGroups)
}

func (c *Client) GroupIdUnassigned(ctx context.Context, budget *Budget, traceID [16]byte) (int, error) {
	return c.groupID(ctx, budget, traceID, MethodGroupIdUnassigned)
}

func (c *Client) groupID(ctx context.Context, budget *Budget, traceID [16]byte, method string) (int, error) {
	var id int
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method: method, payload: struct{}{},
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

func (c *Client) GetGroupInfo(ctx context.Context, budget *Budget, traceID [16]byte, groupID int) (GroupInfo, error) {
	var group GroupInfo
	_, err := c.call(ctx, budget, traceID, rpcRequest{
		method: MethodGetGroupInfoEx, payload: map[string]any{"nGroupId": groupID, "pArrAttributes": []string{"id", AttrGroupName}},
		decode: func(env Envelope) error {
			var info struct {
				ID   *int    `json:"id"`
				Name *string `json:"name"`
			}
			if err := json.Unmarshal(env.PxgRetVal, &info); err != nil || info.ID == nil || *info.ID != groupID || info.Name == nil {
				return ErrMalformedResponse
			}
			group = GroupInfo{ID: groupID, DisplayName: *info.Name}
			return nil
		},
	})
	return group, err
}

// FindHostsRequest describes one bounded native host search.
type FindHostsRequest struct {
	DisplayNameAscending *bool
	DisplayNameEqual     string
	GroupID              int
	Fields               []string
	RowsLimit            int
	AccessorLifetimeSec  int
}

// HostSearchResult contains only evidence needed for the public page.
type HostSearchResult struct {
	Rows       []HostRow
	Exhausted  bool
	CleanupErr error
}

type collection struct {
	Unconfirmed bool
	Accessor    string
	Count       int
}

// HostRow contains the identity attributes needed to validate a native result
// and the optional projected fields requested by the caller.
type HostRow struct {
	HostName        string
	DisplayName     *string
	DisplayNameNull bool
	FQDN            *string
	FQDNNull        bool
	StatusID        *int
	StatusNull      bool
	LastVisible     *time.Time
	LastVisibleNull bool
	GroupID         *int
	InstanceID      *string
	VServerID       *int
}

// SearchHosts owns the accessor from acquisition to release. Reading a short
// chunk advances by the observed row count and never changes the session.
func (c *Client) SearchHosts(ctx context.Context, budget *Budget, traceID [16]byte, req FindHostsRequest) (result HostSearchResult, err error) {
	// On expiry keep the original ID through the release attempt, then
	// discard it even if the server still accepts the cleanup request.
	defer func() {
		if transportAuthKind(err) == AuthSessionExpired {
			c.discardSession()
		}
	}()
	found, err := c.findHosts(ctx, budget, traceID, req)
	if found.Accessor != "" {
		defer func() { result.CleanupErr = c.releaseAccessor(ctx, budget, traceID, found.Accessor) }()
	} else if found.Unconfirmed {
		// The server may have created an accessor without returning its ID.
		// Retire that session without retrying the search or logging in again.
		cleanupCtx, cancel := c.cleanupContext(ctx)
		defer cancel()
		closeErr := c.endSession(cleanupCtx, budget, traceID, c.sessionID, true)
		c.discardSession()
		result.CleanupErr = errors.Join(ErrUnconfirmedAccessor, closeErr)
	}
	if err != nil {
		return result, err
	}
	limit := min(found.Count, req.RowsLimit)
	result.Rows = make([]HostRow, 0, limit)
	for len(result.Rows) < limit {
		rows, err := c.getItemsChunk(ctx, budget, traceID, found.Accessor, len(result.Rows), limit-len(result.Rows))
		if err != nil || len(rows) == 0 {
			return result, err
		}
		result.Rows = append(result.Rows, rows...)
	}
	result.Exhausted = len(result.Rows) == found.Count
	return result, nil
}

func (c *Client) findHosts(ctx context.Context, budget *Budget, traceID [16]byte, req FindHostsRequest) (collection, error) {
	if req.GroupID < 0 || req.RowsLimit <= 0 || req.AccessorLifetimeSec <= 0 || req.AccessorLifetimeSec > 7200 {
		return collection{}, transportErr(MethodFindHosts, "validation", true, ErrMalformedResponse)
	}
	if !budget.valid() {
		return collection{}, transportErr(MethodFindHosts, "budget", true, ErrInvalidBudget)
	}
	if !budget.CanAcquire() {
		return collection{}, transportErr(MethodFindHosts, "budget", true, ErrBudgetExceeded)
	}
	fields, err := hostSearchFields(req.Fields)
	if err != nil {
		return collection{}, transportErr(MethodFindHosts, "validation", true, err)
	}
	params := map[string]any{
		ParamCurVSOnly: true,
		ParamRowsLimit: req.RowsLimit,
	}
	filter := fmt.Sprintf("(%s = %d)", AttrGroupID, req.GroupID)
	if req.DisplayNameEqual != "" {
		literal := strings.ReplaceAll(req.DisplayNameEqual, `"`, `""`)
		filter = fmt.Sprintf(`(&%s(%s = "%s"))`, filter, AttrDisplayName, literal)
	}
	order := make([]any, 0, 1)
	if req.DisplayNameAscending != nil {
		order = append(order, map[string]any{"type": "params", "value": map[string]any{"Name": AttrDisplayName, "Asc": *req.DisplayNameAscending}})
	}
	payload := map[string]any{
		"wstrFilter":        filter,
		"vecFieldsToReturn": fields,
		"vecFieldsToOrder":  order,
		"pParams":           params,
		"lMaxLifeTime":      req.AccessorLifetimeSec,
	}
	var found collection
	rpc, err := c.call(ctx, budget, traceID, rpcRequest{method: MethodFindHosts, payload: payload, decode: found.decode})
	if err != nil {
		// Malformed counts and native errors can still carry an owned handle.
		if accessor, ok, _, decodeErr := decodeAttribute[string](rpc.envelope.Accessor); decodeErr == nil && ok {
			found.Accessor = accessor
		}
		var failure *TransportError
		if rpc.attempted && found.Accessor == "" && errors.As(err, &failure) && failure.PxgError == nil &&
			(failure.HTTPStatus == 0 || failure.HTTPStatus == 200 || failure.HTTPStatus >= 500) {
			found.Unconfirmed = true
		}
	}
	return found, err
}

func (found *collection) decode(env Envelope) error {
	accessor, _, isNull, err := decodeAttribute[string](env.Accessor)
	if err != nil || isNull {
		return ErrMalformedResponse
	}
	found.Accessor = accessor
	count, present, _, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !present || count < 0 || count > math.MaxInt32 || (count > 0 && accessor == "") {
		return ErrMalformedResponse
	}
	found.Count = int(count)
	return nil
}

func (c *Client) getItemsChunk(ctx context.Context, budget *Budget, traceID [16]byte, accessor string, start, count int) ([]HostRow, error) {
	var rows []HostRow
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
			rows, err = decodeHostRows(params.Rows, int(actual))
			return err
		},
	})
	if err != nil {
		return nil, err
	}
	c.lastUsedAt = c.cfg.Now()
	return rows, nil
}

func (c *Client) releaseAccessor(ctx context.Context, budget *Budget, traceID [16]byte, accessor string) error {
	cleanupCtx, cancel := c.cleanupContext(ctx)
	defer cancel()
	_, err := c.doRPC(cleanupCtx, budget, traceID, rpcRequest{
		method: MethodChunkRelease, payload: map[string]any{"strAccessor": accessor}, sessionID: c.sessionID,
		phase: "release", replayUnsafe: true, reserve: true,
	})
	if transportAuthKind(err) == AuthSessionExpired {
		c.discardSession()
	}
	return err
}

func hostSearchFields(requested []string) ([]string, error) {
	fields := make([]string, 0, len(requested)+4)
	seen := make(map[string]struct{}, len(requested)+4)
	for _, field := range requested {
		if field == "" {
			return nil, ErrMalformedResponse
		}
		if _, ok := seen[field]; ok {
			return nil, ErrMalformedResponse
		}
		seen[field] = struct{}{}
		fields = append(fields, field)
	}
	for _, field := range []string{AttrHostName, AttrInstanceID, AttrGroupID, AttrVServerID} {
		if _, ok := seen[field]; ok {
			continue
		}
		seen[field] = struct{}{}
		fields = append(fields, field)
	}
	return fields, nil
}

// The envelope already validated the JSON. Decode only the promised number
// of rows so a broken server cannot expand an entire unrequested result set.
func decodeHostRows(raw jsontext.Value, count int) ([]HostRow, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if start, err := dec.ReadToken(); err != nil || start.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	rows := make([]HostRow, 0, count)
	for range count {
		var item struct {
			Type  string                    `json:"type"`
			Value map[string]jsontext.Value `json:"value"`
		}
		if err := json.UnmarshalDecode(dec, &item); err != nil || item.Type != "params" || item.Value == nil {
			return nil, ErrMalformedResponse
		}
		row, err := decodeHost(item.Value)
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

func optionalDateTime(raw jsontext.Value) (*time.Time, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, len(raw) != 0, nil
	}
	var wrapped struct {
		Type  string     `json:"type"`
		Value *time.Time `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "datetime" || wrapped.Value == nil {
		return nil, false, ErrMalformedResponse
	}
	return new(wrapped.Value.UTC()), false, nil
}

func optionalString(raw jsontext.Value) (*string, bool, error) {
	value, present, isNull, err := decodeAttribute[string](raw)
	if err != nil {
		return nil, false, errors.Join(ErrMalformedResponse, err)
	}
	if isNull {
		return nil, true, nil
	}
	if !present {
		return nil, false, nil
	}
	return &value, false, nil
}

func optionalInt(raw jsontext.Value) (*int, error) {
	value, present, isNull, err := DecodePxgInt64(raw)
	if err != nil {
		return nil, errors.Join(ErrMalformedResponse, err)
	}
	if !present || isNull {
		return nil, nil
	}
	if int64(int(value)) != value {
		return nil, ErrMalformedResponse
	}
	converted := int(value)
	return &converted, nil
}

func decodeHost(params map[string]jsontext.Value) (HostRow, error) {
	hostName, present, isNull, err := decodeAttribute[string](params[AttrHostName])
	if err != nil {
		return HostRow{}, errors.Join(ErrMalformedResponse, err)
	}
	if !present || isNull {
		hostName = ""
	}
	row := HostRow{HostName: hostName}
	if row.DisplayName, row.DisplayNameNull, err = optionalString(params[AttrDisplayName]); err != nil {
		return HostRow{}, err
	}
	if row.FQDN, row.FQDNNull, err = optionalString(params[AttrFQDN]); err != nil {
		return HostRow{}, err
	}
	if row.StatusID, err = optionalInt(params[AttrStatusID]); err != nil {
		return HostRow{}, err
	}
	row.StatusNull = params[AttrStatusID].Kind() == 'n'
	if row.LastVisible, row.LastVisibleNull, err = optionalDateTime(params[AttrLastVisible]); err != nil {
		return HostRow{}, err
	}
	if row.InstanceID, _, err = optionalString(params[AttrInstanceID]); err != nil {
		return HostRow{}, err
	}
	if row.GroupID, err = optionalInt(params[AttrGroupID]); err != nil {
		return HostRow{}, err
	}
	if row.VServerID, err = optionalInt(params[AttrVServerID]); err != nil {
		return HostRow{}, err
	}

	return row, nil
}

func (c *Client) GetHostInfo(ctx context.Context, budget *Budget, traceID [16]byte, host string, attrs []string) (HostRow, error) {
	fields, err := hostSearchFields(attrs)
	if err != nil {
		return HostRow{}, err
	}
	var row HostRow
	_, err = c.call(ctx, budget, traceID, rpcRequest{method: MethodGetHostInfo, payload: map[string]any{"strHostName": host, "pFields2Return": fields}, decode: func(env Envelope) error {
		var params map[string]jsontext.Value
		if e := json.Unmarshal(env.PxgRetVal, &params); e != nil || params == nil {
			return ErrMalformedResponse
		}
		var e error
		row, e = decodeHost(params)
		return e
	}})
	return row, err
}
