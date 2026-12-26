package kscapiadapter

import (
	"cmp"
	"context"
	"time"
)

// Origin identifies the Administration Server context of an observation.
type Origin string

// OriginStandalone identifies records read directly from the configured KSC.
const OriginStandalone Origin = "standalone"

// Coverage describes the rows visible to the current account in the queried
// scope. Complete means every visible match was returned. A complete empty
// page cannot establish that the group contains no devices.
type Coverage string

const (
	CoverageUnknown   Coverage = "unknown"
	CoverageComplete  Coverage = "complete"
	CoverageTruncated Coverage = "truncated"
	CoveragePartial   Coverage = "partial"
)

// StatusState describes KSC device health.
type StatusState string

const (
	StatusOK       StatusState = "ok"
	StatusWarning  StatusState = "warning"
	StatusCritical StatusState = "critical"
	StatusUnknown  StatusState = "unknown"
)

// DeviceStatus is a normalized snapshot of a device's health.
type DeviceStatus struct {
	State   StatusState
	RawCode *int
}

// IssueReason describes why a requested field could not be populated.
type IssueReason string

const (
	IssueNull    IssueReason = "null"
	IssueUnknown IssueReason = "unknown"
)

// FieldIssue records one unmet field projection against a device.
type FieldIssue struct {
	Field  DeviceField
	Reason IssueReason
}

// RootRole is one of the two baseline root roles.
type RootRole string

const (
	RoleManaged    RootRole = "managed"
	RoleUnassigned RootRole = "unassigned"
)

// GroupRoot is one authorized root role.
type GroupRoot struct {
	Ref         GroupRef
	Origin      Origin
	Role        RootRole
	DisplayName string
}

// RootPage is the response of listGroupRoots.
type RootPage struct {
	Items    []GroupRoot
	Coverage Coverage
	HasMore  *bool
	Warnings []Warning
}

// DeviceField is one public field selectable in a search projection.
type DeviceField string

const (
	DisplayName DeviceField = "display_name"

	FQDN DeviceField = "fqdn"

	Status   DeviceField = "status"
	LastSeen DeviceField = "last_seen"
)

// Device is a snapshot of a KSC record.
type Device struct {
	Ref         *DeviceRef
	Origin      Origin
	Unresolved  string
	DisplayName *string
	FQDN        *string
	Status      *DeviceStatus
	LastSeen    *time.Time
	Issues      []FieldIssue
}

// DevicePage is the response of searchDevices.
type DevicePage struct {
	Items    []Device
	Coverage Coverage
	HasMore  *bool
	Error    *Error
	Warnings []Warning
}

// DeviceFilter selects a literal display name using KSC equality.
type DeviceFilter struct {
	Field DeviceField `json:"field"`
	Op    string      `json:"op"`
	Value string      `json:"value"`
}

// DisplayNameIs builds a literal predicate. Search validates the value.
func DisplayNameIs(value string) *DeviceFilter {
	return &DeviceFilter{Field: DisplayName, Op: "eq", Value: value}
}

// DeviceSort specifies one server-side display name ordering.
type DeviceSort struct {
	Field DeviceField `json:"field"`
	Order string      `json:"order"`
}

// DeviceQuery is a searchDevices request.
type DeviceQuery struct {
	Sort   []DeviceSort
	Filter *DeviceFilter
	Group  GroupRef
	Fields []DeviceField
	Limit  int
}

// Limits bounds a client's resource use.
type Limits struct {
	Timeout        time.Duration
	CleanupTimeout time.Duration
	MaxRows        int
	MaxBytes       int64
	MaxRPCs        int
}

// WithDefaults returns a copy with finite defaults for each zero field.
// NewClient still validates the supplied limits, including negative values.
func (l Limits) WithDefaults() Limits {
	return Limits{
		Timeout:        cmp.Or(l.Timeout, 15*time.Second),
		CleanupTimeout: cmp.Or(l.CleanupTimeout, 3*time.Second),
		MaxRows:        cmp.Or(l.MaxRows, maximumSearchLimit),
		MaxBytes:       cmp.Or(l.MaxBytes, 4<<20),
		MaxRPCs:        cmp.Or(l.MaxRPCs, 16),
	}
}

// Credentials holds a KSC account and password. Both are redacted in logs,
// strings and errors.
type Credentials struct {
	account  string
	password string
}

// PasswordCredentials builds Credentials from an account and password.
func PasswordCredentials(account, password string) Credentials {
	return Credentials{account: account, password: password}
}

func (c Credentials) String() string   { return "[REDACTED]" }
func (c Credentials) GoString() string { return "[REDACTED]" }

// CredentialProvider supplies Credentials for a request.
type CredentialProvider func(context.Context) (Credentials, error)

// Operation is one authorized operation.
type Operation string

const (
	OpGetDevice         Operation = "devices.get"
	OpListDeviceFields  Operation = "devices.fields.list"
	OpListGroupRoots    Operation = "groups.roots.list"
	OpSearchDevices     Operation = "devices.search"
	OpGetGroup          Operation = "groups.get"
	OpListGroupChildren Operation = "groups.children.list"
	OpCreateGroup       Operation = "groups.create"
	OpUpdateGroup       Operation = "groups.update"
	OpDeleteGroup       Operation = "groups.delete"
	OpMoveDevices       Operation = "devices.move"
	OpUpdateDevice      Operation = "devices.update"
	OpDeleteDevice      Operation = "devices.delete"
	OpSendDeviceWOL     Operation = "devices.wol.send"
)

// Intent is a normalized, authorized request passing from the boundary to the
// KSC anti-corruption layer.
type Intent struct {
	RequestedDevice  *DeviceRef
	Sort             []DeviceSort
	Filter           *DeviceFilter
	Operation        Operation
	Impact           Impact
	PreviewOnly      bool
	TargetCount      int
	TargetGeneration string
	RequestedGroup   *GroupRef
	ResolvedGroupID  *int
	Fields           []DeviceField
	Limit            int
}

// Authorizer runs before native work and again for each resolved group.
// Initial denial forbids the operation. Scope denial conceals the group.
type Authorizer func(context.Context, Intent) error
