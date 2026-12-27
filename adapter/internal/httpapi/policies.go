package httpapi

import (
	"context"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveOutbreakPoliciesGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().Outbreak(ctx)
	})
}

func (h *Handler) servePolicyGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/policies/{ref}", adapter.RefKindPolicy, func(ctx context.Context, id int) (any, error) {
		return h.client.Policies().Get(ctx, int64(id))
	}, true)
}

func (h *Handler) servePolicyDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/policies/{ref}", "deletePolicy", adapter.RefKindPolicy, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolvePolicyETag(ctx, id)
		return tag, err
	}, func(ctx context.Context, id int) error {
		return h.client.Policies().Delete(ctx, int64(id))
	})
}

func (h *Handler) servePolicyActivate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setPolicyActive")
	raw, _ := pathRef("/v1/policies/{ref}/activate", r.URL.Path)
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return
		}
	}
	var body policyActiveBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			_, tag, err := h.resolvePolicyETag(ctx, id)
			return tag, err
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().SetActive(ctx, int64(id), body.Active); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return body, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) servePolicyRoaming(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("makePolicyRoaming")
	raw, _ := pathRef("/v1/policies/{ref}/roaming", r.URL.Path)
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			_, tag, err := h.resolvePolicyETag(ctx, id)
			return tag, err
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().MakeRoaming(ctx, int64(id)); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"roaming": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) servePolicyProfilesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/policies/{ref}/profiles", adapter.RefKindPolicy, func(ctx context.Context, id int) (any, error) {
		return h.client.Policies().ListProfiles(ctx, int64(id), 1)
	})
}

func (h *Handler) servePolicyProfileDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deletePolicyProfile")
	raw, _ := pathRef("/v1/policies/{ref}/profiles", r.URL.Path)
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return
		}
	}
	var body nameBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			_, tag, err := h.resolvePolicyETag(ctx, id)
			return tag, err
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().DeleteProfile(ctx, int64(id), body.Name); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true, "name": body.Name}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

// --- Event / Incident / Query / Report handlers ---

func (h *Handler) servePolicyCreate(w *responseWriter, r *http.Request, requestID string) {
	var body policyCreateBody
	h.serveWriteBody(w, r, requestID, "createPolicy", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		gid, ok := h.client.ResolveGroupID(body.GroupRef)
		if !ok {
			return nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "group not found"}
		}
		id, err := h.client.Policies().Create(ctx, adapter.PolicyCreateInput{
			DisplayName: body.DisplayName, Product: body.Product, Version: body.Version, GroupID: gid,
			Active: body.Active, Roaming: body.Roaming, AcceptParent: body.AcceptParent,
			ForceChildren: body.ForceChildren, HideOnSlaves: body.HideOnSlaves,
		})
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindPolicy, int(id))
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) servePolicyUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}", r.URL.Path)
	var body policyUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updatePolicy")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			_, tag, err := h.resolvePolicyETag(ctx, id)
			return tag, err
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			in := adapter.PolicyUpdateInput{DisplayName: body.DisplayName, Active: body.Active, Roaming: body.Roaming, AcceptParent: body.AcceptParent, ForceChildren: body.ForceChildren, HideOnSlaves: body.HideOnSlaves}
			if err := h.client.Policies().UpdateData(ctx, int64(id), in); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) servePolicyCopyOrMove(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/copy-move", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body policyCopyBody
	h.serveWriteBody(w, r, requestID, "copyOrMovePolicy", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		gid, ok := h.client.ResolveGroupID(body.NewGroupRef)
		if !ok {
			return nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "group not found"}
		}
		newID, err := h.client.Policies().CopyOrMove(ctx, int64(id), gid, body.DeleteOrigin, adapter.PolicyCopyOptions{DisplayName: body.DisplayName, Active: body.Active})
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindPolicy, int(newID))
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": newID, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) servePolicySetOutbreak(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Entries []outbreakEntryBody `json:"entries"`
	}
	h.serveWriteBody(w, r, requestID, "setOutbreakPolicies", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		entries := make([]adapter.OutbreakPolicy, len(body.Entries))
		for i, e := range body.Entries {
			pid, ok := h.client.VerifyIntResourceRef(e.PolicyRef, adapter.RefKindPolicy)
			if !ok {
				return nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "policy not found"}
			}
			entries[i] = adapter.OutbreakPolicy{PolicyID: int64(pid), Mask: e.Mask}
		}
		if err := h.client.Policies().SetOutbreak(ctx, entries); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": len(entries)}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyContentsGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/contents", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	rev := int64(0)
	if v := r.URL.Query().Get("revision"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid revision", requestID, "revision", nil)
			return
		}
		rev = parsed
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		out, err := h.client.Policies().Contents(ctx, int64(id), rev, 60000, true)
		if err != nil {
			return nil, err
		}
		return map[string]any{"contents": out}, nil
	})
}

func (h *Handler) servePolicyRevert(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/revert", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body policyRevertBody
	h.serveWriteBody(w, r, requestID, "revertPolicy", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		res, err := h.client.Policies().RevertToRevision(ctx, int64(id), body.RevisionID)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"new_revision": res.NewRevision}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyImport(w *responseWriter, r *http.Request, requestID string) {
	var body policyImportBody
	h.serveWriteBody(w, r, requestID, "importPolicy", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		gid, ok := h.client.ResolveGroupID(body.GroupRef)
		if !ok {
			return nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "group not found"}
		}
		data, err := base64.StdEncoding.DecodeString(body.DataB64)
		if err != nil {
			return nil, 0, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "data_base64 must be valid base64"}
		}
		id, err := h.client.Policies().Import(ctx, gid, data)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindPolicy, int(id))
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) servePolicyExportURI(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/export-uri", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		uri, err := h.client.Policies().ExportURI(ctx, int64(id))
		if err != nil {
			return nil, err
		}
		return map[string]any{"uri": uri}, nil
	})
}

func (h *Handler) servePolicyImportURI(w *responseWriter, r *http.Request, requestID string) {
	var body policyImportURIbody
	h.serveWriteBody(w, r, requestID, "importPolicyByUri", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		gid, ok := h.client.ResolveGroupID(body.GroupRef)
		if !ok {
			return nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "group not found"}
		}
		id, err := h.client.Policies().ImportByURI(ctx, body.FileURL, gid, body.ImportAsInactive)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindPolicy, int(id))
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

// --- Profiles ---

func (h *Handler) servePolicyProfileGet(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/policies/{ref}/profiles/{name}"
	raw, _ := pathRef(pat, r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	name, nok := pathParam(pat, r.URL.Path, "name")
	if !ok || !nok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().GetProfile(ctx, int64(id), 0, name)
	})
}

func (h *Handler) servePolicyProfileCreate(w *responseWriter, r *http.Request, requestID string) {
	var (
		id   int
		body profileCreateBody
	)
	h.serveWriteBody(w, r, requestID, "createPolicyProfile", func() bool {
		raw, _ := pathRef("/v1/policies/{ref}/profiles", r.URL.Path)
		var ok bool
		id, ok = h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Policies().CreateProfile(ctx, int64(id), body.Name, body.Attrs, 60000, true)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": out}, http.StatusCreated, nil
	})
}

func (h *Handler) servePolicyProfileUpdate(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/policies/{ref}/profiles/{name}"
	var (
		id   int
		name string
		body profileUpdateBody
	)
	h.serveWriteBody(w, r, requestID, "updatePolicyProfile", func() bool {
		raw, _ := pathRef(pat, r.URL.Path)
		var ok, nok bool
		id, ok = h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
		name, nok = pathParam(pat, r.URL.Path, "name")
		if !ok || !nok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Policies().UpdateProfile(ctx, int64(id), name, body.Attrs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true, "name": name}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyProfileRename(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/policies/{ref}/profiles/{name}/rename"
	var (
		id   int
		name string
		body profileRenameBody
	)
	h.serveWriteBody(w, r, requestID, "renamePolicyProfile", func() bool {
		raw, _ := pathRef(pat, r.URL.Path)
		var ok, nok bool
		id, ok = h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
		name, nok = pathParam(pat, r.URL.Path, "name")
		if !ok || !nok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Policies().RenameProfile(ctx, int64(id), name, body.NewName); err != nil {
			return nil, 0, err
		}
		return map[string]any{"renamed": true, "name": body.NewName}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyProfileSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/policies/{ref}/profiles/{name}/settings"
	raw, _ := pathRef(pat, r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	name, nok := pathParam(pat, r.URL.Path, "name")
	if !ok || !nok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		out, err := h.client.Policies().ProfileSettings(ctx, int64(id), 0, name, 60000, true)
		if err != nil {
			return nil, err
		}
		return map[string]any{"settings": out}, nil
	})
}

func (h *Handler) servePolicyProfilePrioritiesSet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/profiles/priorities", r.URL.Path)
	// priorities segment collides with {name}; treat literally.
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Names []string `json:"names"`
	}
	h.serveWriteBody(w, r, requestID, "setPolicyProfilePriorities", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Policies().SetProfilePriorities(ctx, int64(id), body.Names); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": len(body.Names)}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyEffectiveContentsGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/effective-contents", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	hostID := r.URL.Query().Get("host_id")
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().EffectiveContents(ctx, int64(id), hostID, 60000)
	})
}

func (h *Handler) servePolicyProfileExport(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/policies/{ref}/profiles/{name}/export"
	raw, _ := pathRef(pat, r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	name, nok := pathParam(pat, r.URL.Path, "name")
	if !ok || !nok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		blob, err := h.client.Policies().ExportProfile(ctx, int64(id), name)
		if err != nil {
			return nil, err
		}
		return map[string]any{"size_bytes": len(blob), "data_base64": base64.StdEncoding.EncodeToString(blob)}, nil
	})
}

func (h *Handler) servePolicyProfileImport(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/profiles/import", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body profileImportBody
	h.serveWriteBody(w, r, requestID, "importPolicyProfile", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		data, err := base64.StdEncoding.DecodeString(body.DataB64)
		if err != nil {
			return nil, 0, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "data_base64 must be valid base64"}
		}
		res, err := h.client.Policies().ImportProfile(ctx, int64(id), data)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": res.ProfileName, "new_revision": res.NewRevision}, http.StatusCreated, nil
	})
}

// --- ExtAud ---

func (h *Handler) serveExtAudRevisionGet(w *responseWriter, r *http.Request, requestID string) {
	objID, objType, rev, ok := extAudFromQuery(r)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "object_id, object_type and revision query parameters are required", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().GetExtAudRevision(ctx, objID, objType, rev)
	})
}

func (h *Handler) serveExtAudRevisionDescUpdate(w *responseWriter, r *http.Request, requestID string) {
	var body extAudDescBody
	h.serveWriteBody(w, r, requestID, "updateExtAudRevisionDesc", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Policies().UpdateExtAudRevisionDesc(ctx, body.ObjectID, adapter.ExtAudObjectType(body.ObjectType), body.Revision, body.Description); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveExtAudFinalDelete(w *responseWriter, r *http.Request, requestID string) {
	var body extAudDeleteBody
	h.serveWriteBody(w, r, requestID, "finalDeleteExtAudObjects", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		objects := make([]adapter.ExtAudObjectRef, len(body.Objects))
		for i, o := range body.Objects {
			objects[i] = adapter.ExtAudObjectRef{ObjectID: o.ObjectID, ObjectType: adapter.ExtAudObjectType(o.ObjectType)}
		}
		if err := h.client.Policies().FinalDeleteExtAudObjects(ctx, objects); err != nil {
			return nil, 0, err
		}
		return map[string]any{"deleted": len(objects)}, http.StatusOK, nil
	})
}

func (h *Handler) servePolicyExport(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/export", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		blob, err := h.client.Policies().Export(ctx, int64(id))
		if err != nil {
			return nil, err
		}
		return map[string]any{"size_bytes": len(blob), "data_base64": base64.StdEncoding.EncodeToString(blob)}, nil
	})
}

func (h *Handler) servePolicyProfilePrioritiesGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/policies/{ref}/profiles/priorities", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().ProfilePriorities(ctx, int64(id), 0)
	})
}

func policyRoutes() []route {
	return []route{
		{method: http.MethodPost, path: "/v1/policies", operationID: "createPolicy", serve: (*Handler).servePolicyCreate},
		{method: http.MethodPatch, path: "/v1/policies/{ref}", operationID: "updatePolicy", serve: (*Handler).servePolicyUpdate},
		{method: http.MethodPost, path: "/v1/policies/{ref}/copy-move", operationID: "copyOrMovePolicy", serve: (*Handler).servePolicyCopyOrMove},
		{method: http.MethodPatch, path: "/v1/policies/outbreak", operationID: "setOutbreakPolicies", serve: (*Handler).servePolicySetOutbreak},
		{method: http.MethodGet, path: "/v1/policies/{ref}/contents", operationID: "getPolicyContents", acceptsQuery: true, serve: (*Handler).servePolicyContentsGet},
		{method: http.MethodPost, path: "/v1/policies/{ref}/revert", operationID: "revertPolicy", serve: (*Handler).servePolicyRevert},
		{method: http.MethodPost, path: "/v1/policies/import", operationID: "importPolicy", serve: (*Handler).servePolicyImport},
		{method: http.MethodGet, path: "/v1/policies/{ref}/export-uri", operationID: "exportPolicyUri", serve: (*Handler).servePolicyExportURI},
		{method: http.MethodGet, path: "/v1/policies/{ref}/export", operationID: "exportPolicy", serve: (*Handler).servePolicyExport},
		{method: http.MethodGet, path: "/v1/policies/{ref}/profiles/priorities", operationID: "getPolicyProfilePriorities", serve: (*Handler).servePolicyProfilePrioritiesGet},
		{method: http.MethodPost, path: "/v1/policies/import-uri", operationID: "importPolicyByUri", serve: (*Handler).servePolicyImportURI},
		{method: http.MethodGet, path: "/v1/policies/{ref}/profiles/{name}", operationID: "getPolicyProfile", serve: (*Handler).servePolicyProfileGet},
		{method: http.MethodPost, path: "/v1/policies/{ref}/profiles", operationID: "createPolicyProfile", serve: (*Handler).servePolicyProfileCreate},
		{method: http.MethodPatch, path: "/v1/policies/{ref}/profiles/{name}", operationID: "updatePolicyProfile", serve: (*Handler).servePolicyProfileUpdate},
		{method: http.MethodPost, path: "/v1/policies/{ref}/profiles/{name}/rename", operationID: "renamePolicyProfile", serve: (*Handler).servePolicyProfileRename},
		{method: http.MethodGet, path: "/v1/policies/{ref}/profiles/{name}/settings", operationID: "getPolicyProfileSettings", serve: (*Handler).servePolicyProfileSettingsGet},
		{method: http.MethodPatch, path: "/v1/policies/{ref}/profiles/priorities", operationID: "setPolicyProfilePriorities", serve: (*Handler).servePolicyProfilePrioritiesSet},
		{method: http.MethodGet, path: "/v1/policies/{ref}/effective-contents", operationID: "getEffectivePolicyContents", acceptsQuery: true, serve: (*Handler).servePolicyEffectiveContentsGet},
		{method: http.MethodGet, path: "/v1/policies/{ref}/profiles/{name}/export", operationID: "exportPolicyProfile", serve: (*Handler).servePolicyProfileExport},
		{method: http.MethodPost, path: "/v1/policies/{ref}/profiles/import", operationID: "importPolicyProfile", serve: (*Handler).servePolicyProfileImport},
		{method: http.MethodGet, path: "/v1/ext-aud/revisions", operationID: "getExtAudRevision", serve: (*Handler).serveExtAudRevisionGet},
		{method: http.MethodPatch, path: "/v1/ext-aud/revisions", operationID: "updateExtAudRevisionDesc", serve: (*Handler).serveExtAudRevisionDescUpdate},
		{method: http.MethodPost, path: "/v1/ext-aud/objects/delete", operationID: "finalDeleteExtAudObjects", serve: (*Handler).serveExtAudFinalDelete},
	}
}

func parseRevisionRef(raw string) (int64, int, bool) {
	// Format: <objID>_<revision> as plain text for revision addressing.
	objStr, revStr, ok := strings.Cut(raw, "_")
	if !ok {
		return 0, 0, false
	}
	objID, err1 := strconv.ParseInt(objStr, 10, 64)
	rev, err2 := strconv.Atoi(revStr)
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return objID, rev, true
}

type policyActiveBody struct {
	Active bool `json:"active"`
}

type policyCreateBody struct {
	DisplayName   string `json:"display_name"`
	Product       string `json:"product"`
	Version       string `json:"version"`
	GroupRef      string `json:"group_ref"`
	Active        *bool  `json:"active,omitempty"`
	Roaming       *bool  `json:"roaming,omitempty"`
	AcceptParent  *bool  `json:"accept_parent,omitempty"`
	ForceChildren *bool  `json:"force_children,omitempty"`
	HideOnSlaves  *bool  `json:"hide_on_slaves,omitempty"`
}

type policyUpdateBody struct {
	DisplayName   *string `json:"display_name,omitempty"`
	Active        *bool   `json:"active,omitempty"`
	Roaming       *bool   `json:"roaming,omitempty"`
	AcceptParent  *bool   `json:"accept_parent,omitempty"`
	ForceChildren *bool   `json:"force_children,omitempty"`
	HideOnSlaves  *bool   `json:"hide_on_slaves,omitempty"`
}

type policyCopyBody struct {
	NewGroupRef  string  `json:"new_group_ref"`
	DeleteOrigin bool    `json:"delete_origin,omitempty"`
	DisplayName  *string `json:"display_name,omitempty"`
	Active       *bool   `json:"active,omitempty"`
}

type outbreakEntryBody struct {
	PolicyRef string `json:"policy_ref"`
	Mask      int64  `json:"mask"`
}

type policyRevertBody struct {
	RevisionID int64 `json:"revision_id"`
}

type policyImportBody struct {
	GroupRef string `json:"group_ref"`
	DataB64  string `json:"data_base64"`
}

type policyImportURIbody struct {
	FileURL          string `json:"file_url"`
	GroupRef         string `json:"group_ref"`
	ImportAsInactive bool   `json:"import_as_inactive,omitempty"`
}

type profileCreateBody struct {
	Name  string         `json:"name"`
	Attrs map[string]any `json:"attrs,omitempty"`
}

type profileUpdateBody struct {
	Attrs map[string]any `json:"attrs"`
}

type profileRenameBody struct {
	NewName string `json:"new_name"`
}

type profileImportBody struct {
	DataB64 string `json:"data_base64"`
}

type extAudDescBody struct {
	ObjectID    int64  `json:"object_id"`
	ObjectType  int    `json:"object_type"`
	Revision    int64  `json:"revision"`
	Description string `json:"description"`
}

type extAudDeleteBody struct {
	Objects []struct {
		ObjectID   int64 `json:"object_id"`
		ObjectType int   `json:"object_type"`
	} `json:"objects"`
}

func (h *Handler) serveGroupPoliciesList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/groups/{ref}/policies", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Policies().ListForGroup(r.Context(), gref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) serveGroupEffectivePoliciesList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/groups/{ref}/policies/effective", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Policies().ListEffectiveForGroup(r.Context(), gref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}
