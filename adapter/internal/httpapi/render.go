package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

type rootPage struct {
	Items    []rootItem          `json:"items"`
	Returned int                 `json:"returned"`
	Coverage adapter.Coverage    `json:"coverage"`
	HasMore  *bool               `json:"has_more,omitempty"`
	Warnings []problemDiagnostic `json:"warnings,omitempty"`
}

type devicePage struct {
	Items    []deviceItem        `json:"items"`
	Returned int                 `json:"returned"`
	Coverage adapter.Coverage    `json:"coverage"`
	HasMore  *bool               `json:"has_more,omitempty"`
	Error    *problemDiagnostic  `json:"error,omitempty"`
	Warnings []problemDiagnostic `json:"warnings,omitempty"`
}

type rootItem struct {
	Ref         string           `json:"ref"`
	Origin      adapter.Origin   `json:"origin"`
	Role        adapter.RootRole `json:"role"`
	DisplayName string           `json:"display_name"`
}

type deviceStatus struct {
	State   adapter.StatusState `json:"state"`
	RawCode *int                `json:"raw_code,omitempty"`
}

type deviceItem struct {
	Status      *deviceStatus  `json:"status,omitempty"`
	Ref         *string        `json:"ref,omitempty"`
	Unresolved  string         `json:"unresolved,omitempty"`
	Origin      adapter.Origin `json:"origin"`
	LastSeen    *time.Time     `json:"last_seen,omitempty"`
	FQDN        *string        `json:"fqdn,omitempty"`
	DisplayName *string        `json:"display_name,omitempty"`
	Issues      []fieldIssue   `json:"issues,omitempty"`
}

type fieldIssue struct {
	Field  adapter.DeviceField `json:"field"`
	Reason adapter.IssueReason `json:"reason"`
}

type problemDiagnostic struct {
	Code      adapter.ErrorCode `json:"code"`
	Title     string            `json:"title"`
	RequestID string            `json:"request_id"`
	Recovery  adapter.Recovery  `json:"recovery,omitempty"`
}

func renderRoots(w http.ResponseWriter, page adapter.RootPage, requestID string) error {
	items := make([]rootItem, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, rootItem{
			Ref:         item.Ref.String(),
			Origin:      item.Origin,
			Role:        item.Role,
			DisplayName: item.DisplayName,
		})
	}
	response := rootPage{Items: items, Returned: len(items), Coverage: page.Coverage, HasMore: page.HasMore}
	response.Warnings = renderWarningsWithRequestID(page.Warnings, requestID)
	return writeJSON(w, response)
}

func renderDevicePage(w http.ResponseWriter, page adapter.DevicePage, requestID string) error {
	items := make([]deviceItem, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, renderDevice(item))
	}
	response := devicePage{
		Items: items, Returned: len(items), Coverage: page.Coverage,
		HasMore: page.HasMore, Warnings: renderWarningsWithRequestID(page.Warnings, requestID),
	}
	if page.Error != nil {
		response.Error = &problemDiagnostic{
			Code: page.Error.Code, Title: "Search results are incomplete",
			RequestID: requestID, Recovery: page.Error.Recovery,
		}
	}
	return writeJSON(w, response)
}

func writeJSON(w http.ResponseWriter, value any) error {
	return writeJSONStatus(w, http.StatusOK, value)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, err = w.Write(append(body, '\n'))
	return err
}

func renderWarningsWithRequestID(warnings []adapter.Warning, fallbackRequestID string) []problemDiagnostic {
	if len(warnings) == 0 {
		return nil
	}
	diagnostics := make([]problemDiagnostic, 0, len(warnings))
	for _, warning := range warnings {
		requestID := warning.RequestID
		if requestID == "" {
			requestID = fallbackRequestID
		}
		diagnostics = append(diagnostics, problemDiagnostic{
			Code: warning.Code, Title: warning.Title, RequestID: requestID, Recovery: warning.Recovery,
		})
	}
	return diagnostics
}

func renderDevice(item adapter.Device) deviceItem {
	var ref *string
	if item.Ref != nil {
		value := item.Ref.String()
		ref = &value
	}
	device := deviceItem{
		Ref: ref, Unresolved: item.Unresolved, Origin: item.Origin,
		DisplayName: item.DisplayName, FQDN: item.FQDN, LastSeen: item.LastSeen,
	}
	if item.Status != nil {
		device.Status = &deviceStatus{State: item.Status.State, RawCode: item.Status.RawCode}
	}
	if len(item.Issues) > 0 {
		device.Issues = make([]fieldIssue, 0, len(item.Issues))
		for _, issue := range item.Issues {
			device.Issues = append(device.Issues, fieldIssue{Field: issue.Field, Reason: issue.Reason})
		}
	}
	return device
}
