package kscapi

import "sync"

// methodPolicy defines transport safety and envelope decoding behavior for an
// allowlisted KSC OpenAPI v1.0 method path.
type methodPolicy struct {
	replayUnsafe bool
	ackOnly      bool // expects empty acknowledgement {}
	rawDecode    bool // calls rpc.decodeRaw(body) for non-PxgRetVal out-param envelopes
	allowNull    bool // passes envelope to rpc.decode even when PxgRetVal is empty or null
}

var (
	methodRegistryMu sync.RWMutex
	methodRegistry   = map[string]methodPolicy{}
)

func init() {
	registerMethodPolicies(baseMethodPolicies())
	registerMethodPolicies(w1ExtMethodPolicies())
	registerMethodPolicies(w2TaskMethodPolicies())
	registerMethodPolicies(w3PolicyMethodPolicies())
	registerMethodPolicies(w4EventMethodPolicies())
	registerMethodPolicies(w5DeliveryMethodPolicies())
	registerMethodPolicies(w6AccessTopoMethodPolicies())
	registerMethodPolicies(w7ServerMethodPolicies())
	registerMethodPolicies(w1RemainderMethodPolicies())
}

// registerMethodPolicies inserts method policies into the transport allowlist.
// Duplicate registrations with identical policies are ignored.
func registerMethodPolicies(policies map[string]methodPolicy) {
	methodRegistryMu.Lock()
	defer methodRegistryMu.Unlock()
	for method, policy := range policies {
		methodRegistry[method] = policy
	}
}

func lookupMethodPolicy(method string) (methodPolicy, bool) {
	methodRegistryMu.RLock()
	defer methodRegistryMu.RUnlock()
	p, ok := methodRegistry[method]
	return p, ok
}

func baseMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// Replay-safe reads (PxgRetVal).
		MethodGroupIdGroups:     {},
		MethodGroupIdUnassigned: {},
		MethodGetGroupInfoEx:    {},
		MethodGetHostInfo:       {},

		// Replay-unsafe accessor creation and mutations.
		MethodFindHosts:        {replayUnsafe: true},
		MethodFindGroups:       {replayUnsafe: true},
		MethodAddGroup:         {replayUnsafe: true},
		MethodUpdateGroup:      {replayUnsafe: true, ackOnly: true},
		MethodRemoveGroup:      {replayUnsafe: true, allowNull: true},
		MethodMoveHostsToGroup: {replayUnsafe: true, ackOnly: true},
		MethodRemoveHosts:      {replayUnsafe: true, ackOnly: true},
		MethodUpdateHost:       {replayUnsafe: true, ackOnly: true},
		MethodSendWolSignal:    {replayUnsafe: true, ackOnly: true},
	}
}
