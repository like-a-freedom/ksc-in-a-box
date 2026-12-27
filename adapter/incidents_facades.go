package kscapiadapter

import (
	"context"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (i *Incidents) Delete(ctx context.Context, id int) error {
	return i.client.runExtOp(ctx, OpDeleteIncident, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return i.client.native.DeleteIncident(ctx, b, id)
	})
}
