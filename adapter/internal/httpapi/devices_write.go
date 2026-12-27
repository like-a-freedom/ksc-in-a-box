package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

type moveDevicesBody struct {
	TargetGroupRef string            `json:"target_group_ref"`
	DeviceRefs     []string          `json:"device_refs"`
	ExpectedETags  map[string]string `json:"expected_etags,omitempty"`
}

func (h *Handler) serveDevicesMove(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("moveDevices")
	if !h.precheckWrite(w, r, requestID, desc, true) {
		return
	}
	var body moveDevicesBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if strings.TrimSpace(body.TargetGroupRef) == "" || len(body.DeviceRefs) == 0 || len(body.DeviceRefs) > 100 {
		WriteProblem(w, http.StatusBadRequest, string(adapter.ErrInvalidRequest), "target_group_ref and 1..100 device_refs are required", requestID, "", nil)
		return
	}
	executeWritePipeline(w, r, requestID, body.TargetGroupRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		IsBulk:             true,
		TargetCount:        len(body.DeviceRefs),
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			if _, ok := h.client.VerifyGroupRef(ref); !ok {
				return false
			}
			for _, dr := range body.DeviceRefs {
				if _, ok := h.client.VerifyDeviceRef(dr); !ok {
					return false
				}
			}
			return true
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyGroupRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid group ref")
			}
			view, err := h.client.Groups().Get(ctx, parsed)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.ParseStrongETag(view.ETag)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			target, _ := h.client.VerifyGroupRef(body.TargetGroupRef)
			drefs := make([]adapter.DeviceRef, 0, len(body.DeviceRefs))
			for _, dr := range body.DeviceRefs {
				parsed, _ := h.client.VerifyDeviceRef(dr)
				drefs = append(drefs, parsed)
			}
			out, err := h.client.Devices().Move(ctx, adapter.MoveDevicesInput{
				TargetGroupRef: target,
				DeviceRefs:     drefs,
				ExpectedETags:  body.ExpectedETags,
			})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, "", out.Outcome, out.Guarantee, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveDevicesMovePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("moveDevices")
	var body moveDevicesBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if _, ok := h.client.VerifyGroupRef(body.TargetGroupRef); !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Target group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	count := len(body.DeviceRefs)
	h.writePreview(w, requestID, desc, "", nil, body, &count, nil, []string{"bulk_move_not_live_verified_without_agent"})
}

type updateDeviceBody struct {
	DisplayName string `json:"display_name"`
}

func (h *Handler) serveDeviceUpdate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateDevice")
	if !h.precheckWrite(w, r, requestID, desc, false) {
		return
	}
	rawRef, ok := pathRef("/v1/devices/{ref}", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body updateDeviceBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, rawRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyDeviceRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyDeviceRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			return h.client.Devices().Fingerprint(ctx, parsed)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyDeviceRef(rawRef)
			ifMatch, _ := adapter.ParseStrongETag(r.Header.Get("If-Match"))
			out, err := h.client.Devices().Update(ctx, parsed, adapter.DeviceUpdateInput{DisplayName: body.DisplayName}, adapter.WriteOptions{IfMatch: ifMatch})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveDeviceUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateDevice")
	rawRef, ok := pathRef("/v1/devices/{ref}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body updateDeviceBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if _, ok := h.client.VerifyDeviceRef(rawRef); !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	one := 1
	h.writePreview(w, requestID, desc, "", nil, body, &one, nil, []string{"device_update_not_live_verified_without_agent"})
}

func (h *Handler) serveDeviceDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteDevice")
	rawRef, ok := pathRef("/v1/devices/{ref}", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	executeWritePipeline(w, r, requestID, rawRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyDeviceRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyDeviceRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			return h.client.Devices().Fingerprint(ctx, parsed)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyDeviceRef(rawRef)
			ifMatch, _ := adapter.ParseStrongETag(r.Header.Get("If-Match"))
			out, err := h.client.Devices().Delete(ctx, parsed, adapter.WriteOptions{IfMatch: ifMatch})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveDeviceDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteDevice")
	rawRef, ok := pathRef("/v1/devices/{ref}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	if _, ok := h.client.VerifyDeviceRef(rawRef); !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	one := 1
	h.writePreview(w, requestID, desc, "", nil, nil, &one, []adapter.RiskItem{{Code: "unassigned_only", Message: "Only devices in Unassigned group can be deleted"}}, nil)
}

func (h *Handler) serveDeviceWOL(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("sendDeviceWol")
	rawRef, ok := pathRef("/v1/devices/{ref}/wol", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	executeWritePipeline(w, r, requestID, rawRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyDeviceRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyDeviceRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			if _, err := h.client.Devices().Get(ctx, parsed, []adapter.DeviceField{adapter.DisplayName}); err != nil {
				return adapter.ETag{}, err
			}
			return adapter.ETag{}, nil
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyDeviceRef(rawRef)
			out, err := h.client.Devices().SendWOL(ctx, parsed)
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusAccepted, nil
		},
	})
}

func (h *Handler) serveDeviceWOLPreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("sendDeviceWol")
	rawRef, ok := pathRef("/v1/devices/{ref}/wol/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	if _, ok := h.client.VerifyDeviceRef(rawRef); !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	one := 1
	h.writePreview(w, requestID, desc, "", nil, nil, &one, nil, []string{"wol_not_live_verified_without_agent"})
}
