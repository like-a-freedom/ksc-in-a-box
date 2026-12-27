package kscapiadapter

import "sync"

var (
	descRegistryMu sync.RWMutex
	extraDescFuncs []func() []OperationDescriptor
)

func registerDescriptors(fn func() []OperationDescriptor) {
	descRegistryMu.Lock()
	defer descRegistryMu.Unlock()
	extraDescFuncs = append(extraDescFuncs, fn)
}

func init() {
	registerDescriptors(TagsRulesDescriptors)
	registerDescriptors(NetworkRulesDescriptors)
	registerDescriptors(TasksEventsPolicyDescriptors)
	registerDescriptors(TaskClosureDescriptors)
	registerDescriptors(PolicyClosureDescriptors)
	registerDescriptors(EventClosureDescriptors)
	registerDescriptors(DeliveryClosureDescriptors)
	registerDescriptors(AccessClosureDescriptors)
	registerDescriptors(ServerClosureDescriptors)
	registerDescriptors(GroupRemainderDescriptors)
	registerDescriptors(DeliveryAccessDescriptors)
	registerDescriptors(ServerDescriptors)
}

// AllDescriptors returns cloned descriptors for baseline, core groups-and-devices, and every
// registered domain batch.
func AllDescriptors() []OperationDescriptor {
	out := append(BaselineDescriptors(), CoreDescriptors()...)
	descRegistryMu.RLock()
	fns := append([]func() []OperationDescriptor(nil), extraDescFuncs...)
	descRegistryMu.RUnlock()
	for _, fn := range fns {
		out = append(out, fn()...)
	}
	return out
}

// AllDescriptors returns all registered operation descriptors for this client.
func (c *Client) AllDescriptors() []OperationDescriptor { return AllDescriptors() }

// LookupDescriptor resolves any registered descriptor by its canonical dotted Operation ID.
func LookupDescriptor(op Operation) (OperationDescriptor, bool) {
	for _, d := range AllDescriptors() {
		if d.ID == op {
			return d, true
		}
	}
	return OperationDescriptor{}, false
}

// LookupDescriptorByOpenAPIID resolves any registered descriptor by its
// camelCase OpenAPI operationId.
func LookupDescriptorByOpenAPIID(openAPIID string) (OperationDescriptor, bool) {
	for _, d := range AllDescriptors() {
		if d.OpenAPIOperationID == openAPIID {
			return d, true
		}
	}
	return OperationDescriptor{}, false
}
