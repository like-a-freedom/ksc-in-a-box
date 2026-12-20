package httpapi

import (
	"net/http"
	"testing"
)

func TestCheckJSONContentType(t *testing.T) {
	for _, ct := range []string{"application/json", "Application/JSON; charset=UTF-8", "application/json; CHARSET=\"utf-8\""} {
		if err := checkJSONContentType(http.Header{"Content-Type": {ct}}); err != nil {
			t.Errorf("valid content type %q rejected: %v", ct, err)
		}
	}
	for _, ct := range []string{"", "text/plain", "application/json; charset=latin1", "application/json; extra=1", "application/json; charset*=utf-8''utf-8", "application/json; charset*0=utf-8", "application/json; charset=utf-8; charset*=bogus", "application/json; charset=utf-8; charset=utf-8"} {
		if err := checkJSONContentType(http.Header{"Content-Type": {ct}}); err == nil {
			t.Errorf("invalid content type %q accepted", ct)
		}
	}
	if err := checkJSONContentType(http.Header{"Content-Type": {"application/json", "application/json"}}); err == nil {
		t.Fatal("multiple Content-Type headers accepted")
	}
}
