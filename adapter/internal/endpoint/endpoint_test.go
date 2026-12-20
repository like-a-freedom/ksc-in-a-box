package endpoint

import "testing"

func TestValidateEndpointRejectsUnsafeOrigins(t *testing.T) {
	for _, raw := range []string{
		"http://example.invalid:13299",
		"https://example.invalid",
		"https://example.invalid:0",
		"https://example.invalid:65536",
		"https://example.invalid:13299?",
		"https://example.invalid:13299#",
		"https://example.invalid:13299/api",
		"https://example.invalid:13299%2f",
		"https://example.invalid:13299/%2e",
		"https://[example.invalid]:13299",
		"https://user:pass@example.invalid:13299",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := Origin(raw); err == nil {
				t.Fatalf("Origin(%q) unexpectedly succeeded", raw)
			}
		})
	}
	got, err := Origin("https://example.invalid:13299/")
	if err != nil || got != "https://example.invalid:13299" {
		t.Fatalf("validateEndpoint valid = %q, %v", got, err)
	}
}

func TestListenAddressCannotChangeReadinessURL(t *testing.T) {
	for _, address := range []string{"user@localhost:123", "host/path:123", "host?query:123", "foo#bar:1", "localhost:+443", "bad host:1", "host%2fother:2"} {
		t.Run(address, func(t *testing.T) {
			if _, _, err := SplitAddress(address); err == nil {
				t.Fatal("accepted a non-host or non-decimal port")
			}
		})
	}
}

func TestValidOrigins(t *testing.T) {
	for _, address := range []string{"localhost:443", "example.invalid:13299", "[::1]:13299", "127.0.0.1:8080"} {
		t.Run(address, func(t *testing.T) {
			want := "https://" + address
			if got, err := Origin(want + "/"); err != nil || got != want {
				t.Fatalf("Origin = %q,%v", got, err)
			}
		})
	}
}
