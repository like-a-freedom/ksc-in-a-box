package httpapi

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/netip"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveScanRangesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListScanRanges(ctx)
	})
}

func (h *Handler) serveScanRangeCreate(w *responseWriter, r *http.Request, requestID string) {
	var body scanRangeBody
	h.serveWriteBody(w, r, requestID, "createScanRange", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		res, err := h.client.Discovery().CreateScanRange(ctx, body.toInput())
		if err != nil {
			return nil, 0, err
		}
		payload := map[string]any{"id": res.ID}
		if len(res.InvalidIntervals) > 0 {
			payload["invalid_intervals"] = res.InvalidIntervals
		}
		return payload, http.StatusCreated, nil
	})
}

func (h *Handler) serveScanRangeCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body scanRangeBody
	h.serveWritePreview(w, r, requestID, "createScanRange", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveScanRangeUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/scan-ranges/{ref}", r.URL.Path)
	var body scanRangeBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateScanRange")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindScanRange)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindScanRange)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			cur, err := h.client.Discovery().GetScanRange(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(cur)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindScanRange)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			res, err := h.client.Discovery().UpdateScanRange(ctx, id, body.toInput())
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			payload := map[string]any{"updated": res.Updated}
			if len(res.InvalidIntervals) > 0 {
				payload["invalid_intervals"] = res.InvalidIntervals
			}
			return payload, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveScanRangeUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/scan-ranges/{ref}/preview", r.URL.Path)
	var body scanRangeBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateScanRange")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"ref": raw}, body, nil, nil, nil)
}

func (h *Handler) serveScanRangeNotify(w *responseWriter, r *http.Request, requestID string) {
	h.serveWriteBody(w, r, requestID, "notifyScanTask", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().NotifyScanTask(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"notified": true}, http.StatusOK, nil
	})
}

// --- Networks ---

func (h *Handler) serveNetworkCreate(w *responseWriter, r *http.Request, requestID string) {
	var body nameBody
	h.serveWriteBody(w, r, requestID, "createNetwork", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Discovery().CreateNetwork(ctx, body.Name)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindNlaNetwork, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveNetworkCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body nameBody
	h.serveWritePreview(w, r, requestID, "createNetwork", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveNetworkUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/networks/{ref}", r.URL.Path)
	var body networkUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateNetwork")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindNlaNetwork)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindNlaNetwork)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			net, found, err := h.client.Discovery().GetNetwork(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			if !found {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			return adapter.NewFingerprintETag(net)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindNlaNetwork)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			in := adapter.NetworkInput{ID: id, Name: body.Name, EnableAutoUA: body.EnableAutoUA, Locations: body.Locations}
			if err := h.client.Discovery().UpdateNetwork(ctx, in); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveNetworkUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/networks/{ref}/preview", r.URL.Path)
	var body networkUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateNetwork")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"ref": raw}, body, nil, nil, nil)
}

// --- Subnets ---

func (h *Handler) serveSubnetCreate(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWriteBody(w, r, requestID, "createSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		_, _, settings, err := subnetFromBody(body)
		if err != nil {
			return nil, 0, err
		}
		name, err := h.client.Discovery().CreateSubnet(ctx, settings)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": name}, http.StatusCreated, nil
	})
}

func (h *Handler) serveSubnetCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWritePreview(w, r, requestID, "createSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveSubnetUpdate(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWriteBody(w, r, requestID, "updateSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		ipLE, maskLE, settings, err := subnetFromBody(body)
		if err != nil {
			return nil, 0, err
		}
		settings.IPAddress = nil
		settings.Mask = nil
		name, err := h.client.Discovery().UpdateSubnet(ctx, ipLE, maskLE, settings)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": name}, http.StatusOK, nil
	})
}

func (h *Handler) serveSubnetDelete(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		CIDR string `json:"cidr"`
	}
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteSubnet")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	ipLE, maskLE, _, err := subnetFromBody(subnetBody{CIDR: body.CIDR})
	if err != nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), err.Error(), requestID, "cidr", nil)
		return
	}
	executeWritePipeline(w, r, requestID, body.CIDR, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Discovery().DeleteSubnet(ctx, ipLE, maskLE); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

// --- AD ---

func (h *Handler) serveAdChildOUsList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/children", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		// Root OU id 0 is encoded as plain "0" for listing convenience.
		if raw != "0" {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		id = 0
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdChildOUs(ctx, id)
	})
}

func (h *Handler) serveAdGroupsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdGroups(ctx)
	})
}

func (h *Handler) serveAdOUUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}", r.URL.Path)
	var body adOUUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateAdOU")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if body.EnableAdScan == nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "enable_ad_scan is required", requestID, "enable_ad_scan", nil)
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			if ref == "0" {
				return true
			}
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindAdOU)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id := 0
			if ref != "0" {
				v, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindAdOU)
				if !ok {
					return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
				}
				id = v
			}
			ou, err := h.client.Discovery().GetAdOU(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(ou)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id := 0
			if raw != "0" {
				v, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
				if !ok {
					return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
				}
				id = v
			}
			if err := h.client.Discovery().UpdateAdOU(ctx, id, *body.EnableAdScan); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveAdOUCreate(w *responseWriter, r *http.Request, requestID string) {
	var body adOUCreateBody
	h.serveWriteBody(w, r, requestID, "createAdOU", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().CreateAdOU(ctx, body.ObjectGUID, body.ParentGUID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"created": true, "object_guid": body.ObjectGUID}, http.StatusCreated, nil
	})
}

func (h *Handler) serveAdOUDelete(w *responseWriter, r *http.Request, requestID string) {
	var body adOUDeleteBody
	h.serveWriteBody(w, r, requestID, "deleteAdOU", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().DeleteAdOU(ctx, body.ObjectGUID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"deleted": true}, http.StatusOK, nil
	})
}

// --- Tag rules: get/update/execute/cancel, hosts tags ---

func (h *Handler) serveScanRangeGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/scan-ranges/{ref}", adapter.RefKindScanRange, func(ctx context.Context, id int) (any, error) {
		return h.client.Discovery().GetScanRange(ctx, id)
	})
}

func (h *Handler) serveScanRangeDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/scan-ranges/{ref}", "deleteScanRange", adapter.RefKindScanRange, h.client.Discovery().DeleteScanRange)
}

func (h *Handler) serveScanRangeDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreview(w, r, requestID, "/v1/scan-ranges/{ref}/preview", "deleteScanRange", adapter.RefKindScanRange)
}

func (h *Handler) serveNetworksList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListNetworks(ctx)
	})
}

func (h *Handler) serveNetworkGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/networks/{ref}", adapter.RefKindNlaNetwork, func(ctx context.Context, id int) (any, error) {
		net, found, err := h.client.Discovery().GetNetwork(ctx, id)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, &adapter.Error{Code: adapter.ErrNotFound, Message: "network not found"}
		}
		return net, nil
	})
}

func (h *Handler) serveNetworkDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/networks/{ref}", "deleteNetwork", adapter.RefKindNlaNetwork, h.client.Discovery().DeleteNetwork)
}

func (h *Handler) serveNetworkDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreview(w, r, requestID, "/v1/networks/{ref}/preview", "deleteNetwork", adapter.RefKindNlaNetwork)
}

func (h *Handler) serveAdOUGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/ad/ous/{ref}", adapter.RefKindAdOU, func(ctx context.Context, id int) (any, error) {
		return h.client.Discovery().GetAdOU(ctx, id)
	})
}

// --- Inventory handlers ---

func encodeCIDR(prefix netip.Prefix) (subnet, mask uint32, err error) {
	if !prefix.IsValid() || !prefix.Addr().Is4() {
		return 0, 0, fmt.Errorf("expected valid IPv4 CIDR")
	}
	bits := prefix.Bits()
	var maskBE uint32
	if bits > 0 {
		maskBE = ^uint32(0) << (32 - bits)
	}
	var mb [4]byte
	binary.BigEndian.PutUint32(mb[:], maskBE)
	mask = binary.LittleEndian.Uint32(mb[:])
	masked := prefix.Masked().Addr().As4()
	subnet = binary.LittleEndian.Uint32(masked[:])
	return subnet, mask, nil
}

func subnetFromBody(b subnetBody) (uint32, uint32, adapter.SubnetSettings, error) {
	prefix, err := netip.ParsePrefix(b.CIDR)
	if err != nil {
		return 0, 0, adapter.SubnetSettings{}, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "cidr must be an IPv4 CIDR"}
	}
	subnet, mask, err := encodeCIDR(prefix)
	if err != nil {
		return 0, 0, adapter.SubnetSettings{}, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "cidr must be an IPv4 CIDR"}
	}
	return subnet, mask, adapter.SubnetSettings{IPAddress: &subnet, Mask: &mask, Name: b.Name, Comment: b.Comment}, nil
}

type subnetBody struct {
	CIDR    string  `json:"cidr"`
	Name    *string `json:"name,omitempty"`
	Comment *string `json:"comment,omitempty"`
}

type scanIntervalBody struct {
	IsSubnet   bool   `json:"is_subnet"`
	MaskOrLow  uint32 `json:"mask_or_low"`
	SubnetOrHi uint32 `json:"subnet_or_hi"`
}

type scanRangeBody struct {
	Name        *string            `json:"name,omitempty"`
	LifetimeSec *int               `json:"lifetime_sec,omitempty"`
	ScanEnabled *bool              `json:"scan_enabled,omitempty"`
	Intervals   []scanIntervalBody `json:"intervals,omitempty"`
}

type networkUpdateBody struct {
	Name         *string  `json:"name,omitempty"`
	EnableAutoUA *bool    `json:"enable_auto_ua,omitempty"`
	Locations    []string `json:"locations,omitempty"`
}

type adOUUpdateBody struct {
	EnableAdScan *int `json:"enable_ad_scan,omitempty"`
}

type adOUCreateBody struct {
	ObjectGUID string `json:"object_guid"`
	ParentGUID string `json:"parent_guid,omitempty"`
}

func (b scanRangeBody) toInput() adapter.ScanRangeInput {
	in := adapter.ScanRangeInput{Name: b.Name, LifetimeSec: b.LifetimeSec, ScanEnabled: b.ScanEnabled}
	if b.Intervals != nil {
		in.Intervals = make([]adapter.ScanInterval, len(b.Intervals))
		for i, it := range b.Intervals {
			in.Intervals[i] = adapter.ScanInterval{IsSubnet: it.IsSubnet, MaskOrLow: it.MaskOrLow, SubnetOrHi: it.SubnetOrHi}
		}
	}
	return in
}

type adOUDeleteBody struct {
	ObjectGUID string `json:"object_guid"`
}

func (h *Handler) serveAdChildComputersList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computers", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		if raw != "0" {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		id = 0
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdChildComputers(ctx, id)
	})
}

func (h *Handler) serveGetChildComputer(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computer", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().GetAdChildComputer(ctx, id)
	})
}
