package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLoadConfigStrictJSONAndPathResolution(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	writeConfig := func(body string) error {
		t.Helper()
		return os.WriteFile(path, []byte(body), 0o600)
	}
	valid := `{"listen":"127.0.0.1:8443","tls_cert_file":"tls.crt","tls_key_file":"tls.key","operator_token_file":"operator.token","reference_key_file":"reference.key","target_generation":"install-1","ksc":{"endpoint":"https://ksc.example.invalid:13299","account":"reader","password_file":"password","ca_file":"ca.pem"},"limits":{"operation_timeout_ms":15000,"cleanup_timeout_ms":3000,"server_read_header_timeout_ms":5000,"server_read_timeout_ms":10000,"server_write_timeout_ms":20000,"shutdown_timeout_ms":20000,"max_rows":100,"max_bytes":4194304,"max_rpcs":16,"max_queue":8}}`
	if err := writeConfig(valid); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(t.Context(), path)
	if err != nil {
		t.Fatalf("Load(valid) = %v", err)
	}
	if cfg.TLSCertFile != filepath.Join(dir, "tls.crt") || cfg.KSC.PasswordFile != filepath.Join(dir, "password") || cfg.KSC.CAFile != filepath.Join(dir, "ca.pem") {
		t.Fatalf("config paths not resolved against config directory: dir=%q cfg=%+v", dir, cfg)
	}
	if cfg.Limits == nil || cfg.Limits.MaxQueue == nil || *cfg.Limits.MaxQueue != 8 {
		t.Fatalf("limits not decoded: %+v", cfg.Limits)
	}

	for name, body := range map[string]string{
		"unknown":   `{"unexpected":"value"}`,
		"duplicate": `{"listen":"127.0.0.1:8443","listen":"127.0.0.1:9443"}`,
		"null":      `{"limits":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			if err := writeConfig(body); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(t.Context(), path); err == nil {
				t.Fatalf("Load(%s) accepted invalid JSON", name)
			}
		})
	}
}

func TestLoadConfigTimeoutInequalitiesAndEndpoint(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	base := `{"listen":"127.0.0.1:8443","tls_cert_file":"tls.crt","tls_key_file":"tls.key","operator_token_file":"operator.token","reference_key_file":"reference.key","target_generation":"install-1","ksc":{"endpoint":"https://ksc.example.invalid:13299","account":"reader","password_file":"password"},"limits":{"operation_timeout_ms":15000,"cleanup_timeout_ms":3000,"server_write_timeout_ms":20000,"shutdown_timeout_ms":20000}}`
	cases := []struct {
		name, body, field string
	}{
		{"cleanup-not-shorter", strings.Replace(base, `"cleanup_timeout_ms":3000`, `"cleanup_timeout_ms":15000`, 1), "cleanup_timeout_ms"},
		{"write-deadline-too-short", strings.Replace(base, `"server_write_timeout_ms":20000`, `"server_write_timeout_ms":17000`, 1), "server_write_timeout_ms"},
		{"shutdown-too-short", strings.Replace(base, `"shutdown_timeout_ms":20000`, `"shutdown_timeout_ms":17000`, 1), "shutdown_timeout_ms"},
		{"shutdown-outlives-stop-grace", strings.Replace(base, `"shutdown_timeout_ms":20000`, `"shutdown_timeout_ms":30000`, 1), "shutdown_timeout_ms"},
		{"queue-too-large", strings.Replace(base, `"shutdown_timeout_ms":20000}`, `"shutdown_timeout_ms":20000,"max_queue":1025}`, 1), "max_queue"},
		{"insecure-endpoint", strings.Replace(base, "https://ksc.example.invalid:13299", "http://ksc.example.invalid:13299", 1), "ksc.endpoint"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(t.Context(), path)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("Load() error = %v, want sanitized field %q", err, tc.field)
			}
			if strings.Contains(err.Error(), "reader") || strings.Contains(err.Error(), "password") {
				t.Fatalf("configuration error exposed secret-related input: %v", err)
			}
		})
	}
	defaults := strings.Replace(base, `,"limits":{"operation_timeout_ms":15000,"cleanup_timeout_ms":3000,"server_write_timeout_ms":20000,"shutdown_timeout_ms":20000}`, "", 1)
	if err := os.WriteFile(path, []byte(defaults), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), path); err != nil {
		t.Fatalf("default limits rejected: %v", err)
	}
	zeroQueue := strings.Replace(base, `"shutdown_timeout_ms":20000}`, `"shutdown_timeout_ms":20000,"max_queue":0}`, 1)
	if err := os.WriteFile(path, []byte(zeroQueue), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), path); err != nil {
		t.Fatalf("max_queue=0 rejected: %v", err)
	}
	trailingHash := strings.Replace(base, "https://ksc.example.invalid:13299", "https://ksc.example.invalid:13299#", 1)
	if err := os.WriteFile(path, []byte(trailingHash), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), path); err == nil {
		t.Fatal("endpoint with trailing # was accepted")
	}
	unknownField := `{"untrusted-key-canary":"do-not-leak"}`
	if err := os.WriteFile(path, []byte(unknownField), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), path); err == nil || strings.Contains(err.Error(), "untrusted-key-canary") || !strings.Contains(err.Error(), "unknown_field") || strings.Contains(err.Error(), "do-not-leak") {
		t.Fatalf("sanitizeConfigDecodeError = %v, want sanitized error without untrusted keys or values", err)
	}
}

func TestLoadConfigRejectsUntrustedConfigFileAndDirectory(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	contents := `{"listen":"127.0.0.1:8443","tls_cert_file":"tls.crt","tls_key_file":"tls.key","operator_token_file":"operator.token","reference_key_file":"reference.key","target_generation":"install-1","ksc":{"endpoint":"https://ksc.example.invalid:13299","account":"reader","password_file":"password"}}`
	if err := os.WriteFile(configPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(configPath, 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), configPath); err == nil {
		t.Fatal("world-writable configuration was accepted")
	}
	if err := os.Chmod(configPath, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), configPath); err == nil {
		t.Fatal("configuration in a world-writable directory was accepted")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(dir, "config-link.json")
	if err := os.Symlink(configPath, linkPath); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(t.Context(), linkPath); err == nil {
		t.Fatal("symlinked configuration was accepted")
	}
}

func TestEffectiveLimitsUseClientDefaultsAndPreserveOverrides(t *testing.T) {
	defaults := adapter.Limits{
		Timeout: 15 * time.Second, CleanupTimeout: 3 * time.Second,
		MaxRows: 100, MaxBytes: 4 << 20, MaxRPCs: 16,
	}
	if got := (adapter.Limits{}).WithDefaults(); got != defaults {
		t.Fatalf("documented client defaults changed: %+v", got)
	}
	custom := adapter.Limits{Timeout: 7 * time.Second, CleanupTimeout: 2 * time.Second, MaxRows: 15, MaxBytes: 87654, MaxRPCs: 9}
	for _, tc := range []struct {
		name   string
		config *LimitsConfig
		want   adapter.Limits
		queue  int
	}{
		{name: "omitted", want: defaults, queue: 8},
		{name: "empty", config: &LimitsConfig{}, want: defaults, queue: 8},
		{name: "overrides", config: &LimitsConfig{
			OperationTimeoutMS: new(7000), CleanupTimeoutMS: new(2000), MaxRows: new(15), MaxBytes: new(87654), MaxRPCs: new(9), MaxQueue: new(0),
		}, want: custom, queue: 0},
		{name: "one override", config: &LimitsConfig{MaxRows: new(42)}, want: (adapter.Limits{MaxRows: 42}).WithDefaults(), queue: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.config.Effective()
			if got.Client != tc.want || got.MaxQueue != tc.queue {
				t.Errorf("client limits=%+v queue=%d, want %+v and %d", got.Client, got.MaxQueue, tc.want, tc.queue)
			}
		})
	}
}
