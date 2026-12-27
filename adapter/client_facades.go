package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (inv *Inventory) DeviceKeys(ctx context.Context, ref DeviceRef) ([]kscapi.FDEHostDeviceKey, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.FDEHostDeviceKey
	err = inv.client.runExtOp(ctx, OpGetDeviceKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetDeviceKeys3(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read device keys", err)
	}
	return out, nil
}

func (inv *Inventory) RemovedDeviceKeys(ctx context.Context) ([]kscapi.FDERemovedHostDevice, error) {
	var out []kscapi.FDERemovedHostDevice
	err := inv.client.runExtOp(ctx, OpListDeviceKeysRemoved, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetDevicesInfoForRemovedHosts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list removed device keys", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareObject(ctx context.Context, objID int) (kscapi.HWInvObject, error) {
	var out kscapi.HWInvObject
	err := inv.client.runExtOp(ctx, OpGetHWInvObject, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHWInvObject(ctx, b, objID)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvObject{}, upstreamError("could not read hardware inventory object", err)
	}
	return out, nil
}

// Tags provides tag and host-tagging rule operations bound to a Client.
type Tags struct{ client *Client }

// Discovery provides move rule, scan range, NLA network and AD OU operations.
type Discovery struct{ client *Client }

// Inventory provides software/hardware inventory read operations.
type Inventory struct{ client *Client }

// Tags returns the tag operations facade.
func (c *Client) Tags() *Tags { return &Tags{client: c} }

// Discovery returns the network/move-rule/AD operations facade.
func (c *Client) Discovery() *Discovery { return &Discovery{client: c} }

// Inventory returns the inventory read facade.
func (c *Client) Inventory() *Inventory { return &Inventory{client: c} }

// TagItem is a public view of one tag assigned to a device.
type TagItem struct {
	Value     string `json:"value"`
	ByProduct bool   `json:"by_product,omitempty"`
	ByRule    bool   `json:"by_rule,omitempty"`
}

func (c *Client) runExtOp(ctx context.Context, op Operation, impact Impact, maxBytes int64, fn func(context.Context, *kscapi.Budget, *telemetry.Trace) error) error {
	if c == nil {
		return configError("operation requires a configured client", nil)
	}
	if err := c.authorize(ctx, Intent{Operation: op, Impact: impact, TargetGeneration: c.generation}); err != nil {
		return err
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return err
	}
	defer finish()
	opCtx, trace := telemetry.Operation(opCtx)
	budget := c.budget()
	if maxBytes > budget.MaxBytes {
		budget.MaxBytes = maxBytes
	}
	err = fn(opCtx, budget, trace)
	if impact != ImpactRead {
		outcome := OutcomeSucceeded
		var code ErrorCode
		status := 200
		if err != nil {
			outcome = OutcomeFailed
			var aerr *Error
			if errors.As(err, &aerr) {
				code = aerr.Code
			} else {
				code = ErrUpstreamError
			}
			status = 502
		}
		c.emitAudit(opCtx, trace, op, impact, nil, outcome, GuaranteeAccepted, status, code)
	}
	return err
}

// --- Tags ---

func (inv *Inventory) Products(ctx context.Context) ([]kscapi.InvProduct, error) {
	var out []kscapi.InvProduct
	err := inv.client.runExtOp(ctx, OpListInvProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListInvProducts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list inventory products", err)
	}
	return out, nil
}

func (inv *Inventory) Patches(ctx context.Context) ([]kscapi.InvPatch, error) {
	var out []kscapi.InvPatch
	err := inv.client.runExtOp(ctx, OpListInvPatches, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListInvPatches(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list inventory patches", err)
	}
	return out, nil
}

func (inv *Inventory) ObservedApps(ctx context.Context) ([]string, error) {
	var out []string
	err := inv.client.runExtOp(ctx, OpListObservedApps, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListObservedApps(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list observed apps", err)
	}
	return out, nil
}

// CompetitorIniFiles uses a 2 MiB byte budget because the unfiltered live
// KSC Linux 17.0.0.3992 response is ~624 KB (2,363 entries).
func (inv *Inventory) CompetitorIniFiles(ctx context.Context, filter kscapi.CompetitorIniFilter) ([]kscapi.CompetitorIniFileInfo, error) {
	var out []kscapi.CompetitorIniFileInfo
	err := inv.client.runExtOp(ctx, OpListCompetitorInis, ImpactRead, 2<<20, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListCompetitorIniFiles(ctx, b, filter)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list competitor INI files", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareRules(ctx context.Context) (kscapi.HWInvProcessingRules, error) {
	var out kscapi.HWInvProcessingRules
	err := inv.client.runExtOp(ctx, OpGetHWInvRules, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHWInvProcessingRules(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvProcessingRules{}, upstreamError("could not read hardware inventory rules", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareColumns(ctx context.Context) ([]kscapi.HWInvDynColumn, error) {
	var out []kscapi.HWInvDynColumn
	err := inv.client.runExtOp(ctx, OpListHWInvColumns, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.EnumHWInvDynColumns(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list hardware inventory columns", err)
	}
	return out, nil
}

func (inv *Inventory) DeviceProducts(ctx context.Context, ref DeviceRef) ([]kscapi.InvProduct, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.InvProduct
	err = inv.client.runExtOp(ctx, OpListDeviceInvProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHostInvProducts(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list device inventory products", err)
	}
	return out, nil
}

func (inv *Inventory) DevicePatches(ctx context.Context, ref DeviceRef) ([]kscapi.InvPatch, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.InvPatch
	err = inv.client.runExtOp(ctx, OpListDeviceInvPatches, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHostInvPatches(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list device inventory patches", err)
	}
	return out, nil
}

func (inv *Inventory) AddHWInvObject(ctx context.Context, params map[string]any) (int, error) {
	var out int
	err := inv.client.runExtOp(ctx, OpHWInvStorageAddHWInvObject, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.AddHWInvObject(ctx, b, params)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddHWInvObject", err)
	}
	return out, nil
}

func (inv *Inventory) SetHWInvObject(ctx context.Context, params map[string]any) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageSetHWInvObject, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvObject(ctx, b, params)
	})
}

func (inv *Inventory) DelHWInvObject(ctx context.Context, objID int) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageDelHWInvObject, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvObject(ctx, b, objID)
	})
}

func (inv *Inventory) SetHWInvWriteOffFlag(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageSetWriteOffFlag, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvWriteOffFlag(ctx, b, objID, flag)
	})
}

func (inv *Inventory) SetHWInvProcessingRules(ctx context.Context, params map[string]any) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageSetProcessingRules, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvProcessingRules(ctx, b, params)
	})
}

func (inv *Inventory) ImportHWInvStorage(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := inv.client.runExtOp(ctx, OpHWInvStorageImportHWInvStorage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ImportHWInvStorage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete ImportHWInvStorage", err)
	}
	return out, nil
}

func (inv *Inventory) ImportHWInvStorageCancel(ctx context.Context, requestID string) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageImportHWInvStorageCancel, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.ImportHWInvStorageCancel(ctx, b, requestID)
	})
}

func (inv *Inventory) DelHWInvObject2(ctx context.Context, objIDs []int) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageDelHWInvObject2, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvObject2(ctx, b, objIDs)
	})
}

func (inv *Inventory) SetHWInvCorpFlag2(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageSetCorpFlag2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvCorpFlag2(ctx, b, objID, flag)
	})
}

func (inv *Inventory) SetHWInvWriteOffFlag2(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageSetWriteOffFlag2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvWriteOffFlag2(ctx, b, objID, flag)
	})
}

func (inv *Inventory) AddHWInvDynColumn(ctx context.Context, name string) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageAddDynColumn, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.AddHWInvDynColumn(ctx, b, name)
	})
}

func (inv *Inventory) DelHWInvDynColumn(ctx context.Context, columnID string) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageDelDynColumn, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvDynColumn(ctx, b, columnID)
	})
}

func (inv *Inventory) SetObservedApps(ctx context.Context, apps []string) error {
	return inv.client.runExtOp(ctx, OpInventoryApiSetObservedApps, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetObservedApps(ctx, b, apps)
	})
}

func (inv *Inventory) DeleteUninstalledApps(ctx context.Context, apps []string) error {
	return inv.client.runExtOp(ctx, OpInventoryApiDeleteUninstalledApps, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DeleteUninstalledApps(ctx, b, apps)
	})
}

func (inv *Inventory) ExportHWInvStorage2(ctx context.Context, exportType kscapi.HWInvExportType) (string, error) {
	var out string
	err := inv.client.runExtOp(ctx, OpHWInvStorageExportHWInvStorage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ExportHWInvStorage2(ctx, b, exportType)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not start hardware inventory export", err)
	}
	return out, nil
}

func (inv *Inventory) ExportHWInvStorageGetData(ctx context.Context, asyncID string, maxBytes int) (kscapi.HWInvExportChunk, error) {
	var out kscapi.HWInvExportChunk
	err := inv.client.runExtOp(ctx, OpHWInvStorageExportHWInvStorageGetData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ExportHWInvStorageGetData(ctx, b, asyncID, maxBytes)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvExportChunk{}, upstreamError("could not read hardware inventory export data", err)
	}
	return out, nil
}

func (inv *Inventory) ExportHWInvStorageCancel(ctx context.Context, asyncID string) error {
	return inv.client.runExtOp(ctx, OpHWInvStorageExportHWInvStorageCancel, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.ExportHWInvStorageCancel(ctx, b, asyncID)
	})
}

// Facades for W2 Tasks, W3 Policies, W4 Events/Incidents/Reports.
type Tasks struct{ client *Client }

type Policies struct{ client *Client }

type Events struct{ client *Client }

type Incidents struct{ client *Client }

type Reports struct{ client *Client }

func (c *Client) Tasks() *Tasks { return &Tasks{client: c} }

func (c *Client) Policies() *Policies { return &Policies{client: c} }

func (c *Client) Events() *Events { return &Events{client: c} }

func (c *Client) Incidents() *Incidents { return &Incidents{client: c} }

func (c *Client) Reports() *Reports { return &Reports{client: c} }

// --- W2 Tasks ---

func decodeRawValue(raw jsontext.Value) (any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, upstreamError("could not decode KSC response", err)
	}
	return out, nil
}

func decodeRawMap(raw map[string]jsontext.Value) (map[string]any, error) {
	if raw == nil {
		return nil, nil
	}
	out := make(map[string]any, len(raw))
	for k, v := range raw {
		dv, err := decodeRawValue(v)
		if err != nil {
			return nil, err
		}
		out[k] = dv
	}
	return out, nil
}

func decodeRawSlice(raw []map[string]jsontext.Value) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		dm, err := decodeRawMap(item)
		if err != nil {
			return nil, err
		}
		out = append(out, dm)
	}
	return out, nil
}

// Facades for W5 Delivery/Licensing and W6 Access Control/Topology.
type Delivery struct{ client *Client }

type Licensing struct{ client *Client }

type Access struct{ client *Client }

type Topology struct{ client *Client }

func (c *Client) Delivery() *Delivery { return &Delivery{client: c} }

func (c *Client) Licensing() *Licensing { return &Licensing{client: c} }

func (c *Client) Access() *Access { return &Access{client: c} }

func (c *Client) Topology() *Topology { return &Topology{client: c} }

// --- W5 Delivery ---

// Facades for W7 Server Settings, Application Control, and Mobile Devices.
type Server struct{ client *Client }

type AppControl struct{ client *Client }

type Mobile struct{ client *Client }

func (c *Client) Server() *Server { return &Server{client: c} }

func (c *Client) AppControl() *AppControl { return &AppControl{client: c} }

func (c *Client) Mobile() *Mobile { return &Mobile{client: c} }

// --- W7 Server Settings ---
