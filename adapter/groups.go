package kscapiadapter

import (
	"context"
	"fmt"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Groups performs authorized group discovery against the client's fixed KSC.
type Groups struct{ client *Client }

// Roots returns the managed and unassigned roots in stable role order.
func (g *Groups) Roots(ctx context.Context) (page RootPage, resultErr error) {
	if g == nil || g.client == nil {
		return RootPage{}, configError("group operations require a configured client", nil)
	}
	c := g.client
	if ctx == nil {
		return RootPage{}, apiError(ErrInvalidRequest, "context is required", nil)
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
		return RootPage{}, err
	}
	defer finish()
	if err := c.authorize(opCtx, Intent{Operation: OpListGroupRoots, Impact: ImpactRead, TargetGeneration: c.generation}); err != nil {
		return RootPage{}, err
	}
	traceID := trace.ID
	budget := c.budget()
	managedID, err := c.native.GroupIdGroups(opCtx, budget, traceID)
	if err != nil {
		return RootPage{}, upstreamError("could not resolve managed group", err)
	}
	unassignedID, err := c.native.GroupIdUnassigned(opCtx, budget, traceID)
	if err != nil {
		return RootPage{}, upstreamError("could not resolve unassigned group", err)
	}
	if managedID == unassignedID {
		return RootPage{}, apiError(ErrUpstreamError, "KSC returned contradictory group roles", nil)
	}
	roots := []struct {
		id   int
		role RootRole
	}{
		{id: managedID, role: RoleManaged},
		{id: unassignedID, role: RoleUnassigned},
	}
	items := make([]GroupRoot, 0, len(roots))
	for _, root := range roots {
		resolvedID := root.id
		intent := Intent{Operation: OpListGroupRoots, Impact: ImpactRead, TargetGeneration: c.generation, ResolvedGroupID: &resolvedID}
		if err := c.authorize(opCtx, intent); err != nil {
			return RootPage{}, err
		}
		info, err := c.native.GetGroupInfo(opCtx, budget, traceID, root.id)
		if err != nil {
			return RootPage{}, upstreamError(fmt.Sprintf("could not read %s group", root.role), err)
		}
		ref, err := encodeGroupRootRef(c.key, c.generation, root.role)
		if err != nil {
			return RootPage{}, apiError(ErrInternalError, "could not create group reference", err)
		}
		items = append(items, GroupRoot{Ref: ref, Origin: OriginStandalone, Role: root.role, DisplayName: info.DisplayName})
	}
	hasMore := false
	return RootPage{Items: items, Coverage: CoverageComplete, HasMore: &hasMore}, nil
}
