package kscapiadapter

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Impact classifies the effect of an operation on KSC state.
type Impact string

const (
	ImpactRead        Impact = "read"
	ImpactUpdate      Impact = "update"
	ImpactExecute     Impact = "execute"
	ImpactDestructive Impact = "destructive"
)

func (i Impact) valid() bool {
	switch i {
	case ImpactRead, ImpactUpdate, ImpactExecute, ImpactDestructive:
		return true
	default:
		return false
	}
}

// ReplaySafety describes whether repeating an identical call is safe.
type ReplaySafety string

const (
	ReplayIdempotent    ReplaySafety = "idempotent"
	ReplayNonIdempotent ReplaySafety = "non_idempotent"
	ReplayUnknown       ReplaySafety = "unknown"
)

func (r ReplaySafety) valid() bool {
	switch r {
	case ReplayIdempotent, ReplayNonIdempotent, ReplayUnknown:
		return true
	default:
		return false
	}
}

// BlastRadius bounds the scope affected by an operation.
type BlastRadius string

const (
	BlastRadiusTarget       BlastRadius = "target"
	BlastRadiusGroupSubtree BlastRadius = "group_subtree"
	BlastRadiusServer       BlastRadius = "server"
	BlastRadiusFleet        BlastRadius = "fleet"
)

func (b BlastRadius) valid() bool {
	switch b {
	case BlastRadiusTarget, BlastRadiusGroupSubtree, BlastRadiusServer, BlastRadiusFleet:
		return true
	default:
		return false
	}
}

// PreconditionMode identifies how concurrency freshness is verified.
type PreconditionMode string

const (
	PreconditionNativeRevision PreconditionMode = "native_revision"
	PreconditionFingerprint    PreconditionMode = "fingerprint"
	PreconditionNone           PreconditionMode = "none"
)

func (p PreconditionMode) valid() bool {
	switch p {
	case PreconditionNativeRevision, PreconditionFingerprint, PreconditionNone:
		return true
	default:
		return false
	}
}

// Guarantee is the strongest outcome an operation proves on success.
type Guarantee string

const (
	GuaranteeAccepted  Guarantee = "accepted"
	GuaranteePersisted Guarantee = "persisted"
	GuaranteeVerified  Guarantee = "verified"
	GuaranteeApplied   Guarantee = "applied"
)

func (g Guarantee) valid() bool {
	switch g {
	case GuaranteeAccepted, GuaranteePersisted, GuaranteeVerified, GuaranteeApplied:
		return true
	default:
		return false
	}
}

// DurationKind selects the execution lane and deadline policy.
type DurationKind string

const (
	DurationBounded     DurationKind = "bounded"
	DurationKSCTask     DurationKind = "ksc_task"
	DurationAsyncAction DurationKind = "async_action"
	DurationTransfer    DurationKind = "transfer"
)

func (d DurationKind) valid() bool {
	switch d {
	case DurationBounded, DurationKSCTask, DurationAsyncAction, DurationTransfer:
		return true
	default:
		return false
	}
}

// SecretHandling declares whether an operation carries write-only secret input.
type SecretHandling string

const (
	SecretsNone      SecretHandling = "none"
	SecretsWriteOnly SecretHandling = "write_only"
)

func (s SecretHandling) valid() bool {
	switch s {
	case SecretsNone, SecretsWriteOnly:
		return true
	default:
		return false
	}
}

// EvidenceLevel records how a descriptor's claimed semantics were established.
type EvidenceLevel string

const (
	EvidenceDocumented EvidenceLevel = "documented"
	EvidenceObserved   EvidenceLevel = "observed"
	EvidenceInferred   EvidenceLevel = "inferred"
	EvidenceUnknown    EvidenceLevel = "unknown"
)

func (e EvidenceLevel) valid() bool {
	switch e {
	case EvidenceDocumented, EvidenceObserved, EvidenceInferred, EvidenceUnknown:
		return true
	default:
		return false
	}
}

// OperationDescriptor is the single Go-side source of truth for policy,
// preconditions, deadlines, telemetry and future MCP metadata.
type OperationDescriptor struct {
	ID                 Operation
	OpenAPIOperationID string
	Impact             Impact
	Replay             ReplaySafety
	BlastRadius        BlastRadius
	Precondition       PreconditionMode
	Guarantee          Guarantee
	Duration           DurationKind
	MaxWait            time.Duration
	MaxTargets         int
	Secrets            SecretHandling
	Evidence           EvidenceLevel
	NativeMethods      []string
}

// Clone returns a deep copy so callers cannot mutate registry entries.
func (d OperationDescriptor) Clone() OperationDescriptor {
	d.NativeMethods = slices.Clone(d.NativeMethods)
	return d
}

// Validate checks that every required descriptor invariant holds.
func (d OperationDescriptor) Validate() error {
	id := string(d.ID)
	if id == "" || !strings.Contains(id, ".") || strings.HasPrefix(id, ".") || strings.HasSuffix(id, ".") || strings.Contains(id, "..") {
		return errors.New("descriptor ID must be a non-empty dotted identifier")
	}
	if strings.TrimSpace(d.OpenAPIOperationID) == "" {
		return errors.New("descriptor OpenAPIOperationID is required")
	}
	if !d.Impact.valid() {
		return fmt.Errorf("invalid impact %q", d.Impact)
	}
	if !d.Replay.valid() {
		return fmt.Errorf("invalid replay safety %q", d.Replay)
	}
	if !d.BlastRadius.valid() {
		return fmt.Errorf("invalid blast radius %q", d.BlastRadius)
	}
	if !d.Precondition.valid() {
		return fmt.Errorf("invalid precondition mode %q", d.Precondition)
	}
	if !d.Guarantee.valid() {
		return fmt.Errorf("invalid guarantee %q", d.Guarantee)
	}
	if !d.Duration.valid() {
		return fmt.Errorf("invalid duration kind %q", d.Duration)
	}
	if !d.Secrets.valid() {
		return fmt.Errorf("invalid secret handling %q", d.Secrets)
	}
	if !d.Evidence.valid() {
		return fmt.Errorf("invalid evidence level %q", d.Evidence)
	}
	if d.Duration == DurationAsyncAction && d.MaxWait <= 0 {
		return errors.New("async_action descriptor requires positive MaxWait")
	}
	if d.Duration != DurationAsyncAction && d.MaxWait != 0 {
		return errors.New("MaxWait is valid only for async_action descriptors")
	}
	if d.MaxTargets < 0 {
		return errors.New("MaxTargets cannot be negative")
	}
	if d.Impact == ImpactRead && d.Secrets == SecretsWriteOnly {
		return errors.New("read descriptor cannot declare write_only secrets")
	}
	if d.Impact == ImpactRead && d.Replay == ReplayNonIdempotent {
		return errors.New("read descriptor cannot be non_idempotent")
	}
	return nil
}

// BaselineDescriptors returns cloned descriptors for the implemented read profile.
func BaselineDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		{
			ID:                 OpListGroupRoots,
			OpenAPIOperationID: "listGroupRoots",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.GroupIdGroups", "HostGroup.GroupIdUnassigned", "HostGroup.GetGroupInfoEx"},
		},
		{
			ID:                 OpListDeviceFields,
			OpenAPIOperationID: "listDeviceFields",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
		},
		{
			ID:                 OpGetDevice,
			OpenAPIOperationID: "getDevice",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.GetHostInfo"},
		},
		{
			ID:                 OpSearchDevices,
			OpenAPIOperationID: "searchDevices",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.FindHosts", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"},
		},
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}

// CoreDescriptors returns cloned descriptors for the core W1 Groups and Devices
// operations. None are exposed on production HTTP routes until their route
// binders, OpenAPI parity and live acceptance checks pass.
func CoreDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		{
			ID:                 OpGetGroup,
			OpenAPIOperationID: "getGroup",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.GetGroupInfoEx"},
		},
		{
			ID:                 OpListGroupChildren,
			OpenAPIOperationID: "listGroupChildren",
			Impact:             ImpactRead,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.FindGroups", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"},
		},
		{
			ID:                 OpCreateGroup,
			OpenAPIOperationID: "createGroup",
			Impact:             ImpactUpdate,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.AddGroup", "HostGroup.GetGroupInfoEx"},
		},
		{
			ID:                 OpUpdateGroup,
			OpenAPIOperationID: "updateGroup",
			Impact:             ImpactUpdate,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.UpdateGroup", "HostGroup.GetGroupInfoEx"},
		},
		{
			ID:                 OpDeleteGroup,
			OpenAPIOperationID: "deleteGroup",
			Impact:             ImpactDestructive,
			Replay:             ReplayNonIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteeVerified,
			Duration:           DurationAsyncAction,
			MaxWait:            30 * time.Second,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"HostGroup.RemoveGroup", "AsyncActionStateChecker.CheckActionState"},
		},
		{
			ID:                 OpMoveDevices,
			OpenAPIOperationID: "moveDevices",
			Impact:             ImpactUpdate,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteePersisted,
			Duration:           DurationBounded,
			MaxTargets:         100,
			Secrets:            SecretsNone,
			Evidence:           EvidenceDocumented,
			NativeMethods:      []string{"HostGroup.MoveHostsToGroup"},
		},
		{
			ID:                 OpUpdateDevice,
			OpenAPIOperationID: "updateDevice",
			Impact:             ImpactUpdate,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteePersisted,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceDocumented,
			NativeMethods:      []string{"HostGroup.UpdateHost"},
		},
		{
			ID:                 OpDeleteDevice,
			OpenAPIOperationID: "deleteDevice",
			Impact:             ImpactDestructive,
			Replay:             ReplayNonIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionFingerprint,
			Guarantee:          GuaranteePersisted,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceDocumented,
			NativeMethods:      []string{"HostGroup.RemoveHosts"},
		},
		{
			ID:                 OpSendDeviceWOL,
			OpenAPIOperationID: "sendDeviceWol",
			Impact:             ImpactExecute,
			Replay:             ReplayIdempotent,
			BlastRadius:        BlastRadiusTarget,
			Precondition:       PreconditionNone,
			Guarantee:          GuaranteeAccepted,
			Duration:           DurationBounded,
			Secrets:            SecretsNone,
			Evidence:           EvidenceObserved,
			NativeMethods:      []string{"WolSender.SendWolSignal"},
		},
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}

// W1DescriptorByOpenAPIID looks up a W1 descriptor by its OpenAPI operationId.
func W1DescriptorByOpenAPIID(openAPIID string) (OperationDescriptor, bool) {
	for _, d := range CoreDescriptors() {
		if d.OpenAPIOperationID == openAPIID {
			return d, true
		}
	}
	return OperationDescriptor{}, false
}

// DescriptorByOpenAPIID looks up a baseline descriptor by its OpenAPI operationId.
func DescriptorByOpenAPIID(openAPIID string) (OperationDescriptor, bool) {
	for _, d := range BaselineDescriptors() {
		if d.OpenAPIOperationID == openAPIID {
			return d, true
		}
	}
	return OperationDescriptor{}, false
}
