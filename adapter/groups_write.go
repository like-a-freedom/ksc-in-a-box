package kscapiadapter

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (g *Groups) requireClient() (*Client, error) {
	if g == nil || g.client == nil {
		return nil, configError("group operations require a configured client", nil)
	}
	return g.client, nil
}

func (c *Client) resolveGroupID(ctx context.Context, budget *kscapi.Budget, traceID [16]byte, ref GroupRef) (int, error) {
	role, childID, isChild, err := decodeGroupRef(c.key, c.generation, ref)
	if err != nil {
		return 0, err
	}
	if isChild {
		return childID, nil
	}
	if role == RoleManaged {
		id, err := c.native.GroupIdGroups(ctx, budget, traceID)
		if err != nil {
			return 0, upstreamError("could not resolve managed group", err)
		}
		return id, nil
	}
	id, err := c.native.GroupIdUnassigned(ctx, budget, traceID)
	if err != nil {
		return 0, upstreamError("could not resolve unassigned group", err)
	}
	return id, nil
}

func (c *Client) buildGroupView(det kscapi.GroupDetails) (GroupView, error) {
	etag, err := GroupFingerprintETag(det.ParentID, det.Name)
	if err != nil {
		return GroupView{}, apiError(ErrInternalError, "could not compute group ETag", err)
	}
	view := GroupView{
		Name:            det.Name,
		ChildGroupCount: det.ChildGroupCount,
		ChildHostCount:  det.ChildHostCount,
		CreatedAt:       det.CreationDate,
		UpdatedAt:       det.LastUpdate,
		ETag:            etag.HeaderValue(),
	}
	// Root group 0 (Managed devices) uses grp_1_ root refs, supplied by Get.
	if det.ID > 0 {
		ref, err := encodeGroupChildRef(c.key, c.generation, det.ID)
		if err != nil {
			return GroupView{}, apiError(ErrInternalError, "could not encode group reference", err)
		}
		view.Ref = ref
	}
	if det.ParentID > 0 {
		parentRef, pErr := encodeGroupChildRef(c.key, c.generation, det.ParentID)
		if pErr == nil {
			view.ParentRef = &parentRef
		}
	} else if det.ParentID == 0 {
		parentRef, pErr := encodeGroupRootRef(c.key, c.generation, RoleManaged)
		if pErr == nil {
			view.ParentRef = &parentRef
		}
	}
	return view, nil
}

func (c *Client) emitAudit(ctx context.Context, trace *telemetry.Trace, op Operation, impact Impact, refs []string, outcome Outcome, guarantee Guarantee, status int, errCode ErrorCode) {
	if c.auditSink == nil {
		return
	}
	ev := AuditEvent{
		Time:        time.Now().UTC(),
		RequestID:   trace.RequestID,
		TraceID:     trace.RequestID,
		OperationID: op,
		Impact:      impact,
		TargetRefs:  refs,
		Outcome:     outcome,
		Guarantee:   guarantee,
		HTTPStatus:  status,
		ErrorCode:   errCode,
	}
	_ = c.auditSink(ctx, ev)
}

func auditStatus(outcome Outcome, err error) (int, ErrorCode) {
	if err == nil {
		if outcome == OutcomeAccepted {
			return 202, ""
		}
		return 200, ""
	}
	var apiErr *Error
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case ErrForbidden:
			return 403, apiErr.Code
		case ErrNotFound:
			return 404, apiErr.Code
		case ErrConflict:
			return 409, apiErr.Code
		case ErrPreconditionFailed:
			return 412, apiErr.Code
		case ErrPreconditionRequired:
			return 428, apiErr.Code
		case ErrInvalidRequest, ErrInvalidReference:
			return 400, apiErr.Code
		case ErrTimeout:
			return 504, apiErr.Code
		default:
			return 502, apiErr.Code
		}
	}
	return 502, ErrUpstreamError
}

// Get reads one group by root or child reference and returns its strong fp1: ETag.
func (g *Groups) Get(ctx context.Context, ref GroupRef) (view GroupView, resultErr error) {
	c, err := g.requireClient()
	if err != nil {
		return GroupView{}, err
	}
	if ctx == nil {
		return GroupView{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	defer func() { completeRead(trace, CoverageComplete, 1, resultErr, nil) }()

	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return GroupView{}, err
	}
	defer finish()

	if err := c.authorize(opCtx, Intent{Operation: OpGetGroup, Impact: ImpactRead, TargetGeneration: c.generation}); err != nil {
		return GroupView{}, err
	}
	budget := c.budget()
	groupID, err := c.resolveGroupID(opCtx, budget, trace.ID, ref)
	if err != nil {
		return GroupView{}, err
	}
	if err := c.authorize(opCtx, Intent{Operation: OpGetGroup, Impact: ImpactRead, TargetGeneration: c.generation, ResolvedGroupID: &groupID}); err != nil {
		return GroupView{}, err
	}
	det, err := c.native.GetGroupDetails(opCtx, budget, trace.ID, groupID)
	if err != nil {
		return GroupView{}, upstreamError("could not read group", err)
	}
	view, err = c.buildGroupView(det)
	if err != nil {
		return GroupView{}, err
	}
	view.Ref = ref
	return view, nil
}

// Children lists direct child groups under parentRef within client limits.
func (g *Groups) Children(ctx context.Context, parentRef GroupRef) (page GroupChildrenPage, resultErr error) {
	c, err := g.requireClient()
	if err != nil {
		return GroupChildrenPage{}, err
	}
	if ctx == nil {
		return GroupChildrenPage{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	defer func() {
		if page.Coverage == "" {
			page.Coverage = CoverageUnknown
		}
		page.Warnings = completeRead(trace, page.Coverage, len(page.Items), resultErr, page.Warnings)
	}()

	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return GroupChildrenPage{}, err
	}
	defer finish()

	if err := c.authorize(opCtx, Intent{Operation: OpListGroupChildren, Impact: ImpactRead, TargetGeneration: c.generation}); err != nil {
		return GroupChildrenPage{}, err
	}
	budget := c.budget()
	parentID, err := c.resolveGroupID(opCtx, budget, trace.ID, parentRef)
	if err != nil {
		return GroupChildrenPage{}, err
	}
	res, err := c.native.FindChildGroups(opCtx, budget, trace.ID, parentID, c.limits.MaxRows, 60)
	if res.CleanupErr != nil {
		page.Warnings = append(page.Warnings, Warning{Code: ErrCleanupFailed, Title: "KSC iterator cleanup could not be confirmed"})
	}
	if err != nil {
		return page, upstreamError("could not list child groups", err)
	}
	items := make([]GroupView, 0, len(res.Rows))
	for _, row := range res.Rows {
		view, err := c.buildGroupView(row)
		if err != nil {
			return GroupChildrenPage{}, err
		}
		items = append(items, view)
	}
	hasMore := !res.Exhausted
	page.Items = items
	page.Coverage = CoverageComplete
	if !res.Exhausted {
		page.Coverage = CoveragePartial
	}
	page.HasMore = &hasMore
	return page, nil
}

// Create creates a child group under input.ParentRef and rereads it to return a verified ETag.
func (g *Groups) Create(ctx context.Context, input CreateGroupInput) (out WriteOutcome[GroupView], resultErr error) {
	c, err := g.requireClient()
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if ctx == nil {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	var refs []string
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpCreateGroup, ImpactUpdate, refs, outcome, GuaranteeVerified, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpCreateGroup, Impact: ImpactUpdate, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if input.ParentRef.IsZero() || strings.TrimSpace(input.Name) == "" {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "parent_ref and non-empty name are required", nil)
	}
	refs = []string{input.ParentRef.String()}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	defer finish()

	budget := c.budget()
	parentID, err := c.resolveGroupID(opCtx, budget, trace.ID, input.ParentRef)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	id, err := c.native.AddGroup(opCtx, budget, trace.ID, parentID, input.Name)
	if err != nil {
		return WriteOutcome[GroupView]{}, upstreamError("could not create group", err)
	}
	det, err := c.native.GetGroupDetails(opCtx, budget, trace.ID, id)
	if err != nil {
		return WriteOutcome[GroupView]{}, upstreamError("created group could not be reread", err)
	}
	view, err := c.buildGroupView(det)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	refs = append(refs, view.Ref.String())
	return WriteOutcome[GroupView]{
		Operation: OpCreateGroup,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteeVerified,
		ETag:      view.ETag,
		Resource:  &view,
	}, nil
}

// Update renames an existing child group after verifying opts.IfMatch when supplied.
func (g *Groups) Update(ctx context.Context, ref GroupRef, input UpdateGroupInput, opts WriteOptions) (out WriteOutcome[GroupView], resultErr error) {
	c, err := g.requireClient()
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if ctx == nil {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := []string{ref.String()}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpUpdateGroup, ImpactUpdate, refs, outcome, GuaranteeVerified, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpUpdateGroup, Impact: ImpactUpdate, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if ref.IsZero() || strings.TrimSpace(input.Name) == "" {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "group ref and non-empty name are required", nil)
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	defer finish()

	budget := c.budget()
	groupID, err := c.resolveGroupID(opCtx, budget, trace.ID, ref)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	before, err := c.native.GetGroupDetails(opCtx, budget, trace.ID, groupID)
	if err != nil {
		return WriteOutcome[GroupView]{}, upstreamError("could not read group before update", err)
	}
	currentETag, err := GroupFingerprintETag(before.ParentID, before.Name)
	if err != nil {
		return WriteOutcome[GroupView]{}, apiError(ErrInternalError, "could not compute group ETag", err)
	}
	if !opts.IfMatch.IsZero() && !opts.IfMatch.Equal(currentETag) {
		return WriteOutcome[GroupView]{}, apiError(ErrPreconditionFailed, "group state changed since last read", nil)
	}
	if err := c.native.UpdateGroup(opCtx, budget, trace.ID, groupID, input.Name); err != nil {
		return WriteOutcome[GroupView]{}, upstreamError("could not update group", err)
	}
	after, err := c.native.GetGroupDetails(opCtx, budget, trace.ID, groupID)
	if err != nil {
		return WriteOutcome[GroupView]{}, upstreamError("updated group could not be reread", err)
	}
	view, err := c.buildGroupView(after)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	view.Ref = ref
	return WriteOutcome[GroupView]{
		Operation: OpUpdateGroup,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteeVerified,
		ETag:      view.ETag,
		Resource:  &view,
	}, nil
}

// Delete removes an empty child group on the isolated asyncGate lane so ordinary
// read traffic on gate stays responsive while KSC finalizes RemoveGroup.
func (g *Groups) Delete(ctx context.Context, ref GroupRef, opts WriteOptions) (out WriteOutcome[GroupView], resultErr error) {
	c, err := g.requireClient()
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if ctx == nil {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := []string{ref.String()}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpDeleteGroup, ImpactDestructive, refs, outcome, GuaranteeVerified, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpDeleteGroup, Impact: ImpactDestructive, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if ref.IsZero() {
		return WriteOutcome[GroupView]{}, apiError(ErrInvalidRequest, "group ref is required", nil)
	}

	wait := opts.MaxWait
	if wait <= 0 {
		wait = 30 * time.Second
	}
	asyncCtx, finishAsync, err := c.beginAsync(ctx, wait)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	defer finishAsync()

	_, childID, isChild, err := decodeGroupRef(c.key, c.generation, ref)
	if err != nil {
		return WriteOutcome[GroupView]{}, err
	}
	if !isChild {
		return WriteOutcome[GroupView]{}, apiError(ErrConflict, "root groups cannot be deleted", nil)
	}

	// Acquire gate briefly to read/verify ETag and initiate RemoveGroup, then
	// release gate BEFORE polling AsyncActionStateChecker on asyncGate.
	var actionGUID string
	var sessionID string
	var runner *kscapi.AsyncActionRunner
	if err := func() error {
		opCtx, finish, err := c.begin(asyncCtx)
		if err != nil {
			return err
		}
		defer finish()

		budget := c.budget()
		before, err := c.native.GetGroupDetails(opCtx, budget, trace.ID, childID)
		if err != nil {
			return upstreamError("could not read group before delete", err)
		}
		currentETag, err := GroupFingerprintETag(before.ParentID, before.Name)
		if err != nil {
			return apiError(ErrInternalError, "could not compute group ETag", err)
		}
		if !opts.IfMatch.IsZero() && !opts.IfMatch.Equal(currentETag) {
			return apiError(ErrPreconditionFailed, "group state changed since last read", nil)
		}
		actionGUID, sessionID, err = c.native.StartRemoveGroup(opCtx, budget, trace.ID, childID)
		if err != nil {
			return upstreamError("could not start group deletion", err)
		}
		runner = c.native.NewAsyncActionRunner()
		return nil
	}(); err != nil {
		return WriteOutcome[GroupView]{}, err
	}

	res, err := runner.Poll(asyncCtx, sessionID, actionGUID, nil)
	if err != nil {
		return WriteOutcome[GroupView]{
			Operation: OpDeleteGroup,
			Outcome:   OutcomeUnknown,
			Reconcile: &ReconcileHint{Method: "GET", Href: "/v1/groups/" + ref.String()},
		}, apiError(ErrOutcomeUnknown, "group deletion outcome could not be confirmed", err)
	}
	if res.Outcome == kscapi.ActionFailed {
		if kscapi.IsGroupNotEmptyState(res.StateData) {
			return WriteOutcome[GroupView]{}, apiError(ErrConflict, "group is not empty", kscapi.ErrGroupNotEmpty)
		}
		return WriteOutcome[GroupView]{}, apiError(ErrUpstreamError, "group deletion failed", nil)
	}
	if res.Outcome != kscapi.ActionSucceeded {
		return WriteOutcome[GroupView]{
			Operation: OpDeleteGroup,
			Outcome:   OutcomeUnknown,
			Reconcile: &ReconcileHint{Method: "GET", Href: "/v1/groups/" + ref.String()},
		}, apiError(ErrOutcomeUnknown, "group deletion did not finalize cleanly", nil)
	}
	return WriteOutcome[GroupView]{
		Operation: OpDeleteGroup,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteeVerified,
	}, nil
}
