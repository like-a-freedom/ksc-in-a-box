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
	registerDescriptors(W1ExtDescriptors)
	registerDescriptors(W1ClosureDescriptors)
	registerDescriptors(W2To4Descriptors)
	registerDescriptors(W2ClosureDescriptors)
	registerDescriptors(W3ClosureDescriptors)
	registerDescriptors(W4ClosureDescriptors)
	registerDescriptors(W5ClosureDescriptors)
	registerDescriptors(W6ClosureDescriptors)
	registerDescriptors(W7ClosureDescriptors)
	registerDescriptors(W1RemainderDescriptors)
	registerDescriptors(W5To6Descriptors)
	registerDescriptors(W7Descriptors)
}

// AllDescriptors returns cloned descriptors for baseline, W1, W1.4, and every
// registered subsequent wave (W2-W7).
func AllDescriptors() []OperationDescriptor {
	out := append(BaselineDescriptors(), W1Descriptors()...)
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
