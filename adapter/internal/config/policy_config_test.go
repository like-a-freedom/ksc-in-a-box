package config

import (
	"testing"
)

func TestValidateFilePolicyAndAuditLogRules(t *testing.T) {
	base := func() FileConfig {
		return FileConfig{
			Listen:           "127.0.0.1:8443",
			TLSCertFile:      "tls.crt",
			TLSKeyFile:       "tls.key",
			BearerTokenFile:  "token",
			ReferenceKeyFile: "ref.key",
			TargetGeneration: "gen-1",
			KSC: KSCFileConfig{
				Endpoint:     "https://ksc.example:13299",
				Account:      "reader",
				PasswordFile: "pass",
			},
		}
	}

	t.Run("default config stays read-only without audit file", func(t *testing.T) {
		cfg := base()
		if err := ValidateFile(cfg); err != nil {
			t.Fatalf("ValidateFile: %v", err)
		}
		pol, err := cfg.Policy.ToCapabilityPolicy(cfg.TargetGeneration)
		if err != nil {
			t.Fatalf("ToCapabilityPolicy: %v", err)
		}
		if pol.AllowsMutations() {
			t.Fatal("default config must be read-only")
		}
	})

	t.Run("write policy requires audit_log_file", func(t *testing.T) {
		cfg := base()
		cfg.Policy = &PolicyConfig{AllowedImpacts: []string{"read", "update"}}
		if err := ValidateFile(cfg); err == nil {
			t.Fatal("expected error when writes enabled without audit_log_file")
		}
		cfg.AuditLogFile = "audit.jsonl"
		if err := ValidateFile(cfg); err != nil {
			t.Fatalf("expected valid config with audit_log_file, got %v", err)
		}
	})

	t.Run("async limits validate bounds and supply defaults", func(t *testing.T) {
		cfg := base()
		eff := cfg.Limits.Effective()
		if eff.AsyncActionMaxWait <= 0 || eff.AsyncMaxInFlight != 1 || eff.MaxUploadBytes != 64<<20 {
			t.Fatalf("unexpected async defaults: %+v", eff)
		}
		badInFlight := 5
		cfg.Limits = &LimitsConfig{AsyncMaxInFlight: &badInFlight}
		if err := ValidateFile(cfg); err == nil {
			t.Fatal("expected error for async_max_in_flight > 4")
		}
	})
}
