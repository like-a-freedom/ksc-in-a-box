package kscapiadapter

import (
	"context"
	"slices"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

const (
	defaultSearchLimit = 50
	maximumSearchLimit = 100
)

// Search returns direct members of one authenticated group root. It never
// follows descendants and owns the native accessor until cleanup completes.
func (d *Devices) Search(ctx context.Context, q DeviceQuery) (page DevicePage, resultErr error) {
	page = DevicePage{Items: make([]Device, 0), Coverage: CoverageUnknown}
	if d == nil || d.client == nil || d.client.gate == nil {
		return page, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return page, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	defer func() {
		if page.Coverage == "" {
			page.Coverage = CoverageUnknown
		}
		page.Warnings = completeRead(trace, page.Coverage, len(page.Items), resultErr, page.Warnings)
	}()

	if q.Group.IsZero() {
		return page, &Error{Code: ErrInvalidReference, Message: "group reference is required", Path: "group"}
	}
	if q.Limit < 0 || q.Limit > maximumSearchLimit {
		return page, &Error{Code: ErrInvalidRequest, Message: "limit must be between 0 and 100", Path: "limit"}
	}
	limit := q.Limit
	if limit == 0 {
		limit = defaultSearchLimit
		if limit > c.limits.MaxRows {
			limit = c.limits.MaxRows
		}
	}
	if limit > c.limits.MaxRows {
		return page, &Error{Code: ErrInvalidRequest, Message: "limit exceeds the configured row limit", Path: "limit"}
	}
	fields := projectionFields(q.Fields)
	projection, err := validateProjection(fields)
	if err != nil {
		return page, err
	}
	fields = slices.Clone(fields)
	filter := q.Filter.clone()
	if err := filter.validate(); err != nil {
		return page, err
	}
	var ascending *bool
	if q.Sort != nil {
		if len(q.Sort) != 1 || !sortable(q.Sort[0].Field) || (q.Sort[0].Order != "asc" && q.Sort[0].Order != "desc") {
			return page, &Error{Code: ErrInvalidRequest, Message: "unsupported ordering", Path: "sort"}
		}
		ascending = new(q.Sort[0].Order == "asc")
	}
	order := slices.Clone(q.Sort)
	searchCtx, finish, err := c.begin(ctx)
	if err != nil {
		return page, err
	}
	defer finish()
	authorize := func(resolved *int) error {
		return c.authorize(searchCtx, Intent{
			Operation: OpSearchDevices, Impact: ImpactRead, TargetGeneration: c.generation,
			RequestedGroup: new(q.Group), ResolvedGroupID: resolved,
			Sort: slices.Clone(order), Filter: filter.clone(), Fields: slices.Clone(fields), Limit: limit,
		})
	}
	if err := authorize(nil); err != nil {
		return page, err
	}
	role, err := decodeGroupRootRef(c.key, c.generation, q.Group)
	if err != nil {
		return page, err
	}
	traceID := trace.ID
	budget := c.budget()
	groupID, err := c.resolveRootGroup(searchCtx, budget, traceID, role)
	if err != nil {
		return page, upstreamError("could not resolve requested group", err)
	}
	if err := authorize(new(groupID)); err != nil {
		return page, err
	}
	var name string
	if filter != nil {
		name = filter.Value
	}
	result, err := c.native.SearchHosts(searchCtx, budget, traceID, kscapi.FindHostsRequest{
		DisplayNameAscending: ascending, DisplayNameEqual: name, GroupID: groupID, Fields: projection, RowsLimit: limit + 1, AccessorLifetimeSec: 60,
	})
	if result.CleanupErr != nil {
		page.Warnings = append(page.Warnings, Warning{Code: ErrCleanupFailed, Title: "KSC result cleanup could not be confirmed", Recovery: "The server will expire any outstanding result set."})
	}
	// Check the complete observed scope, including the lookahead, before
	// projecting a single item or disclosing a count.
	for _, row := range result.Rows {
		if row.GroupID == nil || *row.GroupID != groupID || row.VServerID == nil || *row.VServerID != 0 {
			return page, apiError(ErrNotFound, "requested group is unavailable", nil)
		}
	}
	returned := min(len(result.Rows), limit)
	page.Items = make([]Device, 0, returned)
	for _, row := range result.Rows[:returned] {
		page.Items = append(page.Items, projectDevice(c.key, c.generation, row, fields))
	}
	if err != nil {
		if len(page.Items) == 0 {
			return page, upstreamError("could not search requested group", err)
		}
		page.Coverage = CoveragePartial
		page.Error = upstreamError("search results are incomplete", err)
		return page, page.Error
	}
	switch {
	case len(result.Rows) > limit:
		page.Coverage = CoverageTruncated
		page.HasMore = boolValue(true)
	case result.Exhausted:
		page.Coverage = CoverageComplete
		page.HasMore = boolValue(false)
	}
	return page, nil
}

func (c *Client) resolveRootGroup(ctx context.Context, budget *kscapi.Budget, traceID [16]byte, role RootRole) (int, error) {
	switch role {
	case RoleManaged:
		return c.native.GroupIdGroups(ctx, budget, traceID)
	case RoleUnassigned:
		return c.native.GroupIdUnassigned(ctx, budget, traceID)
	default:
		return 0, invalidReference()
	}
}

func projectDevice(key ReferenceKey, generation string, row kscapi.HostRow, fields []DeviceField) Device {
	device := Device{Origin: OriginStandalone}
	for _, field := range fields {
		var missing, null bool
		switch field {
		case DisplayName:
			device.DisplayName = row.DisplayName
			missing, null = row.DisplayName == nil, row.DisplayNameNull
		case FQDN:
			device.FQDN = row.FQDN
			missing, null = row.FQDN == nil, row.FQDNNull
		case Status:
			missing, null = row.StatusID == nil, row.StatusNull
			if !missing {
				device.Status = projectStatus(*row.StatusID)
			}
		case LastSeen:
			device.LastSeen = row.LastVisible
			missing, null = row.LastVisible == nil, row.LastVisibleNull
		}
		if missing {
			reason := IssueUnknown
			if null {
				reason = IssueNull
			}
			device.Issues = append(device.Issues, FieldIssue{Field: field, Reason: reason})
		}
	}
	ref, err := encodeDeviceRef(key, generation, row.HostName, stringOrEmpty(row.InstanceID))
	if err != nil {
		device.Unresolved = "identity_unresolved"
		return device
	}
	device.Ref = &ref
	return device
}

// KSC 17 Host general statuses. Numeric order is not severity order.
func projectStatus(code int) *DeviceStatus {
	switch code {
	case 0:
		return &DeviceStatus{State: StatusOK}
	case 1:
		return &DeviceStatus{State: StatusCritical}
	case 2:
		return &DeviceStatus{State: StatusWarning}
	default:
		return &DeviceStatus{State: StatusUnknown, RawCode: new(code)}
	}
}

func stringOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func boolValue(value bool) *bool { return &value }
