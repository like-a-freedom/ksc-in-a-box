package kscapiadapter

import (
	"context"
	"strings"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Fingerprint returns the current strong fp1: ETag for ref using the live group ID
// and display name without exposing raw native group IDs to callers.
func (d *Devices) Fingerprint(ctx context.Context, ref DeviceRef) (ETag, error) {
	if d == nil || d.client == nil {
		return ETag{}, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return ETag{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return ETag{}, err
	}
	defer finish()
	if err := c.authorize(opCtx, Intent{Operation: OpGetDevice, Impact: ImpactRead, TargetGeneration: c.generation, RequestedDevice: new(ref)}); err != nil {
		return ETag{}, err
	}
	host, instance, err := decodeDeviceRef(c.key, c.generation, ref)
	if err != nil {
		return ETag{}, err
	}
	row, err := c.native.GetHostInfo(opCtx, c.budget(), trace.ID, host, []string{"KLHST_WKS_DN", "KLHST_WKS_GROUPID", "KLHST_INSTANCEID", "KLVSRV_ID"})
	if err != nil {
		return ETag{}, upstreamError("could not read device fingerprint", err)
	}
	if row.HostName != host || row.InstanceID == nil || *row.InstanceID != instance || row.GroupID == nil || *row.GroupID < 0 || row.VServerID == nil || *row.VServerID != 0 {
		return ETag{}, apiError(ErrNotFound, "requested resource is unavailable", nil)
	}
	if err := c.authorize(opCtx, Intent{Operation: OpGetDevice, Impact: ImpactRead, TargetGeneration: c.generation, RequestedDevice: new(ref), ResolvedGroupID: new(*row.GroupID)}); err != nil {
		return ETag{}, err
	}
	dn := ""
	if row.DisplayName != nil {
		dn = *row.DisplayName
	}
	return DeviceFingerprintETag(*row.GroupID, dn)
}

// Update modifies writable metadata attributes on a single device.
func (d *Devices) Update(ctx context.Context, ref DeviceRef, input DeviceUpdateInput, opts WriteOptions) (out WriteOutcome[Device], resultErr error) {
	if d == nil || d.client == nil {
		return WriteOutcome[Device]{}, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return WriteOutcome[Device]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := []string{ref.String()}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpUpdateDevice, ImpactUpdate, refs, outcome, GuaranteePersisted, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpUpdateDevice, Impact: ImpactUpdate, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[Device]{}, err
	}
	if ref.IsZero() || strings.TrimSpace(input.DisplayName) == "" {
		return WriteOutcome[Device]{}, apiError(ErrInvalidRequest, "device ref and display_name are required", nil)
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return WriteOutcome[Device]{}, err
	}
	defer finish()

	host, _, err := decodeDeviceRef(c.key, c.generation, ref)
	if err != nil {
		return WriteOutcome[Device]{}, err
	}
	budget := c.budget()
	before, err := c.native.GetHostInfo(opCtx, budget, trace.ID, host, []string{"KLHST_WKS_DN", "KLHST_WKS_GROUPID"})
	if err != nil {
		return WriteOutcome[Device]{}, upstreamError("could not read device before update", err)
	}
	currentGroup := 0
	if before.GroupID != nil {
		currentGroup = *before.GroupID
	}
	currentDN := ""
	if before.DisplayName != nil {
		currentDN = *before.DisplayName
	}
	currentETag, err := DeviceFingerprintETag(currentGroup, currentDN)
	if err != nil {
		return WriteOutcome[Device]{}, apiError(ErrInternalError, "could not compute device ETag", err)
	}
	if !opts.IfMatch.IsZero() && !opts.IfMatch.Equal(currentETag) {
		return WriteOutcome[Device]{}, apiError(ErrPreconditionFailed, "device state changed since last read", nil)
	}
	info := map[string]any{"KLHST_WKS_DN": input.DisplayName}
	if err := c.native.UpdateHost(opCtx, budget, trace.ID, host, info); err != nil {
		return WriteOutcome[Device]{}, upstreamError("could not update device", err)
	}
	newETag, _ := DeviceFingerprintETag(currentGroup, input.DisplayName)
	return WriteOutcome[Device]{
		Operation: OpUpdateDevice,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteePersisted,
		ETag:      newETag.HeaderValue(),
	}, nil
}

// Move moves up to 100 devices into input.TargetGroupRef with all-or-nothing ETag precheck.
func (d *Devices) Move(ctx context.Context, input MoveDevicesInput) (out BulkWriteOutcome, resultErr error) {
	if d == nil || d.client == nil {
		return BulkWriteOutcome{}, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return BulkWriteOutcome{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := make([]string, 0, len(input.DeviceRefs))
	for _, r := range input.DeviceRefs {
		refs = append(refs, r.String())
	}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpMoveDevices, ImpactUpdate, refs, outcome, GuaranteePersisted, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpMoveDevices, Impact: ImpactUpdate, TargetGeneration: c.generation}); err != nil {
		return BulkWriteOutcome{}, err
	}
	if input.TargetGroupRef.IsZero() || len(input.DeviceRefs) == 0 || len(input.DeviceRefs) > 100 {
		return BulkWriteOutcome{}, apiError(ErrInvalidRequest, "target_group_ref and 1..100 device_refs are required", nil)
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return BulkWriteOutcome{}, err
	}
	defer finish()

	budget := c.budget()
	targetID, err := c.resolveGroupID(opCtx, budget, trace.ID, input.TargetGroupRef)
	if err != nil {
		return BulkWriteOutcome{}, err
	}
	hosts := make([]string, 0, len(input.DeviceRefs))
	for _, ref := range input.DeviceRefs {
		host, _, err := decodeDeviceRef(c.key, c.generation, ref)
		if err != nil {
			return BulkWriteOutcome{}, err
		}
		if expected, ok := input.ExpectedETags[ref.String()]; ok && expected != "" {
			info, err := c.native.GetHostInfo(opCtx, budget, trace.ID, host, []string{"KLHST_WKS_DN", "KLHST_WKS_GROUPID"})
			if err != nil {
				return BulkWriteOutcome{}, upstreamError("could not verify device before move", err)
			}
			gid := 0
			if info.GroupID != nil {
				gid = *info.GroupID
			}
			dn := ""
			if info.DisplayName != nil {
				dn = *info.DisplayName
			}
			actual, err := DeviceFingerprintETag(gid, dn)
			if err != nil {
				return BulkWriteOutcome{}, apiError(ErrInternalError, "could not compute device ETag", err)
			}
			if actual.HeaderValue() != expected {
				return BulkWriteOutcome{}, apiError(ErrPreconditionFailed, "device state changed before bulk move", nil)
			}
		}
		hosts = append(hosts, host)
	}
	if err := c.native.MoveHostsToGroup(opCtx, budget, trace.ID, targetID, hosts); err != nil {
		return BulkWriteOutcome{}, upstreamError("could not move devices", err)
	}
	targets := make([]TargetOutcome, 0, len(input.DeviceRefs))
	for _, ref := range input.DeviceRefs {
		targets = append(targets, TargetOutcome{Ref: ref.String(), Outcome: OutcomeSucceeded})
	}
	return BulkWriteOutcome{
		Operation: OpMoveDevices,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteePersisted,
		Targets:   targets,
		Counts:    OutcomeCounts{Succeeded: len(targets)},
	}, nil
}

// Delete removes a device only when it currently resides in the Unassigned group.
func (d *Devices) Delete(ctx context.Context, ref DeviceRef, opts WriteOptions) (out WriteOutcome[Device], resultErr error) {
	if d == nil || d.client == nil {
		return WriteOutcome[Device]{}, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return WriteOutcome[Device]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := []string{ref.String()}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpDeleteDevice, ImpactDestructive, refs, outcome, GuaranteePersisted, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpDeleteDevice, Impact: ImpactDestructive, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[Device]{}, err
	}
	if ref.IsZero() {
		return WriteOutcome[Device]{}, apiError(ErrInvalidRequest, "device ref is required", nil)
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return WriteOutcome[Device]{}, err
	}
	defer finish()

	host, _, err := decodeDeviceRef(c.key, c.generation, ref)
	if err != nil {
		return WriteOutcome[Device]{}, err
	}
	budget := c.budget()
	unassignedID, err := c.native.GroupIdUnassigned(opCtx, budget, trace.ID)
	if err != nil {
		return WriteOutcome[Device]{}, upstreamError("could not resolve unassigned group", err)
	}
	info, err := c.native.GetHostInfo(opCtx, budget, trace.ID, host, []string{"KLHST_WKS_DN", "KLHST_WKS_GROUPID"})
	if err != nil {
		return WriteOutcome[Device]{}, upstreamError("could not read device before delete", err)
	}
	hasGroup := info.GroupID != nil
	gid := 0
	if hasGroup {
		gid = *info.GroupID
	}
	dn := ""
	if info.DisplayName != nil {
		dn = *info.DisplayName
	}
	currentETag, err := DeviceFingerprintETag(gid, dn)
	if err != nil {
		return WriteOutcome[Device]{}, apiError(ErrInternalError, "could not compute device ETag", err)
	}
	if !opts.IfMatch.IsZero() && !opts.IfMatch.Equal(currentETag) {
		return WriteOutcome[Device]{}, apiError(ErrPreconditionFailed, "device state changed since last read", nil)
	}
	if !hasGroup || gid != unassignedID {
		return WriteOutcome[Device]{}, apiError(ErrConflict, "managed device must be moved to Unassigned before deletion", nil)
	}
	if err := c.native.RemoveUnassignedHosts(opCtx, budget, trace.ID, []string{host}, true); err != nil {
		return WriteOutcome[Device]{}, upstreamError("could not remove device", err)
	}
	return WriteOutcome[Device]{
		Operation: OpDeleteDevice,
		Outcome:   OutcomeSucceeded,
		Guarantee: GuaranteePersisted,
	}, nil
}

// SendWOL dispatches a Wake-on-LAN signal for one device.
func (d *Devices) SendWOL(ctx context.Context, ref DeviceRef) (out WriteOutcome[WOLResult], resultErr error) {
	if d == nil || d.client == nil {
		return WriteOutcome[WOLResult]{}, configError("device operations require a configured client", nil)
	}
	c := d.client
	if ctx == nil {
		return WriteOutcome[WOLResult]{}, apiError(ErrInvalidRequest, "context is required", nil)
	}
	ctx, trace := telemetry.Operation(ctx)
	refs := []string{ref.String()}
	defer func() {
		status, code := auditStatus(out.Outcome, resultErr)
		outcome := out.Outcome
		if outcome == "" {
			outcome = OutcomeRejected
		}
		c.emitAudit(ctx, trace, OpSendDeviceWOL, ImpactExecute, refs, outcome, GuaranteeAccepted, status, code)
	}()

	if err := c.authorize(ctx, Intent{Operation: OpSendDeviceWOL, Impact: ImpactExecute, TargetGeneration: c.generation}); err != nil {
		return WriteOutcome[WOLResult]{}, err
	}
	if ref.IsZero() {
		return WriteOutcome[WOLResult]{}, apiError(ErrInvalidRequest, "device ref is required", nil)
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return WriteOutcome[WOLResult]{}, err
	}
	defer finish()

	host, _, err := decodeDeviceRef(c.key, c.generation, ref)
	if err != nil {
		return WriteOutcome[WOLResult]{}, err
	}
	budget := c.budget()
	if err := c.native.SendWolSignal(opCtx, budget, trace.ID, []string{host}); err != nil {
		return WriteOutcome[WOLResult]{}, upstreamError("could not send Wake-on-LAN signal", err)
	}
	res := WOLResult{Ref: ref}
	return WriteOutcome[WOLResult]{
		Operation: OpSendDeviceWOL,
		Outcome:   OutcomeAccepted,
		Guarantee: GuaranteeAccepted,
		Resource:  &res,
	}, nil
}
