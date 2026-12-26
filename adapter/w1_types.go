package kscapiadapter

import (
	"time"
)

// GroupView represents one KSC group returned by W1 read/write operations.
// It carries a strong fp1: fingerprint ETag over canonical writable fields.
type GroupView struct {
	Ref             GroupRef   `json:"ref"`
	ParentRef       *GroupRef  `json:"parent_ref,omitempty"`
	Name            string     `json:"name"`
	ChildGroupCount *int       `json:"child_group_count,omitempty"`
	ChildHostCount  *int       `json:"child_host_count,omitempty"`
	CreatedAt       *time.Time `json:"created_at,omitempty"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
	ETag            string     `json:"etag"`
}

// GroupChildrenPage holds a bounded direct-child group listing.
type GroupChildrenPage struct {
	Items    []GroupView `json:"items"`
	Coverage Coverage    `json:"coverage"`
	HasMore  *bool       `json:"has_more,omitempty"`
	Warnings []Warning   `json:"warnings,omitempty"`
}

// CreateGroupInput specifies the parent group and name for a new child group.
type CreateGroupInput struct {
	ParentRef GroupRef `json:"parent_ref"`
	Name      string   `json:"name"`
}

// UpdateGroupInput specifies the mutable group name patch.
type UpdateGroupInput struct {
	Name string `json:"name"`
}

// DeviceUpdateInput specifies writable host metadata attributes.
type DeviceUpdateInput struct {
	DisplayName string `json:"display_name,omitempty"`
}

// MoveDevicesInput moves up to 100 devices into TargetGroupRef.
// ExpectedETags optionally supplies per-ref fp1: ETags for all-or-nothing precheck.
type MoveDevicesInput struct {
	TargetGroupRef GroupRef          `json:"target_group_ref"`
	DeviceRefs     []DeviceRef       `json:"device_refs"`
	ExpectedETags  map[string]string `json:"expected_etags,omitempty"`
}

// WOLResult reports Wake-on-LAN acceptance for one device.
type WOLResult struct {
	Ref DeviceRef `json:"ref"`
}
