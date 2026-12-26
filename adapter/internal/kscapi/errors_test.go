package kscapi

import (
	"net/http"
	"testing"
)

func TestTransportErrorUnsupportedMethodAndW1ResourceUnavailable(t *testing.T) {
	unimpl := &TransportError{
		Method:     "/api/v1.0/NoSuchClass.NoSuchMethod",
		HTTPStatus: http.StatusOK,
		PxgError:   &PxgError{Module: "KLSTD", Code: 1194, Subcode: 0},
	}
	if !unimpl.IsUnsupportedMethod() {
		t.Fatal("expected KLSTD 1194 on HTTP 200 to classify as unsupported method")
	}
	if unimpl.ResourceUnavailable() {
		t.Fatal("unsupported method must not classify as missing resource")
	}

	http404 := &TransportError{Method: "/api/v1.0/Foo.Bar", HTTPStatus: http.StatusNotFound}
	if !http404.IsUnsupportedMethod() {
		t.Fatal("expected HTTP 404 to classify as unsupported method")
	}

	for _, method := range []string{MethodFindGroups, MethodUpdateGroup, MethodRemoveGroup, MethodUpdateHost, MethodMoveHostsToGroup, MethodRemoveHosts} {
		err := &TransportError{Method: method, HTTPStatus: http.StatusOK, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}
		if !err.ResourceUnavailable() {
			t.Fatalf("expected %s KLSTD 1186 to classify as ResourceUnavailable", method)
		}
		if err.IsUnsupportedMethod() {
			t.Fatalf("expected %s KLSTD 1186 not to classify as unsupported method", method)
		}
	}
}
