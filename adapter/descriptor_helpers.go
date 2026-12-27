package kscapiadapter

func readDesc(id Operation, openAPIID string, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactRead,
		Replay:             ReplayIdempotent,
		BlastRadius:        BlastRadiusTarget,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeVerified,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceObserved,
		NativeMethods:      methods,
	}
}

func deleteDesc(id Operation, openAPIID string, evidence EvidenceLevel, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactDestructive,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusServer,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           evidence,
		NativeMethods:      methods,
	}
}

func updateDescW1(id Operation, openAPIID string, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactUpdate,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusServer,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceObserved,
		NativeMethods:      methods,
	}
}

func execDesc(id Operation, openAPIID string, duration DurationKind, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactExecute,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusTarget,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           duration,
		Secrets:            SecretsNone,
		Evidence:           EvidenceDocumented,
		NativeMethods:      methods,
	}
}

func updateDesc(id Operation, openAPIID string, radius BlastRadius, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactUpdate,
		Replay:             ReplayUnknown,
		BlastRadius:        radius,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceDocumented,
		NativeMethods:      methods,
	}
}

func withPrecondition(d OperationDescriptor, mode PreconditionMode) OperationDescriptor {
	d.Precondition = mode
	return d
}
