// Package config decodes standalone service settings and checks that the
// server can accommodate the public client's effective operation budgets.
package config

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"net/netip"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/endpoint"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/secretfile"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/strictjson"
)

const (
	defaultReadHeaderTimeout = 5000
	defaultReadTimeout       = 10000
	defaultWriteTimeout      = 20000
	defaultShutdownTimeout   = 20000
	defaultMaxQueue          = 8
	maxQueueLimit            = 1024
	defaultDrainTimeout      = 15000
	defaultStopGracePeriod   = 30000
	defaultAsyncMaxWaitMS    = 120000
	defaultAsyncMaxInFlight  = 1
	maxAsyncInFlightLimit    = 4
	defaultTransferTimeoutMS = 120000
	defaultMaxUploadBytes    = int64(64 << 20)
	defaultMaxDownloadBytes  = int64(64 << 20)
)

// PolicyConfig configures operator capability switches in config.json.
// When omitted, the service operates strictly read-only.
type PolicyConfig struct {
	AllowedImpacts    []string `json:"allowed_impacts,omitempty"`
	AllowOperations   []string `json:"allow_operations,omitempty"`
	DenyOperations    []string `json:"deny_operations,omitempty"`
	RequireIfMatchFor []string `json:"require_if_match_for,omitempty"`
}

// ToCapabilityPolicy converts validated JSON strings into an adapter.CapabilityPolicy.
func (p *PolicyConfig) ToCapabilityPolicy(targetGeneration string) (*adapter.CapabilityPolicy, error) {
	if p == nil {
		return adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: targetGeneration})
	}
	impacts := make([]adapter.Impact, len(p.AllowedImpacts))
	for i, s := range p.AllowedImpacts {
		impacts[i] = adapter.Impact(s)
	}
	require := make([]adapter.Impact, len(p.RequireIfMatchFor))
	for i, s := range p.RequireIfMatchFor {
		require[i] = adapter.Impact(s)
	}
	return adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  targetGeneration,
		AllowedImpacts:    impacts,
		AllowOperations:   p.AllowOperations,
		DenyOperations:    p.DenyOperations,
		RequireIfMatchFor: require,
	})
}

// LimitsConfig contains optional positive runtime limits from config.json.
type LimitsConfig struct {
	OperationTimeoutMS        *int   `json:"operation_timeout_ms"`
	CleanupTimeoutMS          *int   `json:"cleanup_timeout_ms"`
	ServerReadHeaderTimeoutMS *int   `json:"server_read_header_timeout_ms"`
	ServerReadTimeoutMS       *int   `json:"server_read_timeout_ms"`
	ServerWriteTimeoutMS      *int   `json:"server_write_timeout_ms"`
	ShutdownTimeoutMS         *int   `json:"shutdown_timeout_ms"`
	AsyncActionMaxWaitMS      *int   `json:"async_action_max_wait_ms"`
	AsyncMaxInFlight          *int   `json:"async_max_in_flight"`
	TransferTimeoutMS         *int   `json:"transfer_timeout_ms"`
	MaxUploadBytes            *int64 `json:"max_upload_bytes"`
	MaxDownloadBytes          *int64 `json:"max_download_bytes"`
	MaxRows                   *int   `json:"max_rows"`
	MaxBytes                  *int   `json:"max_bytes"`
	MaxRPCs                   *int   `json:"max_rpcs"`
	MaxQueue                  *int   `json:"max_queue"`
}

// KSCFileConfig is the KSC connection and credential section of config.json.
type KSCFileConfig struct {
	Endpoint     string `json:"endpoint"`
	Account      string `json:"account"`
	PasswordFile string `json:"password_file"`
	CAFile       string `json:"ca_file"`
}

// FileConfig is the standalone service configuration loaded from config.json.
type FileConfig struct {
	Listen           string        `json:"listen"`
	TLSCertFile      string        `json:"tls_cert_file"`
	TLSKeyFile       string        `json:"tls_key_file"`
	BearerTokenFile  string        `json:"operator_token_file"`
	ReferenceKeyFile string        `json:"reference_key_file"`
	TargetGeneration string        `json:"target_generation"`
	KSC              KSCFileConfig `json:"ksc"`
	Limits           *LimitsConfig `json:"limits,omitempty"`
	Policy           *PolicyConfig `json:"policy,omitempty"`
	AuditLogFile     string        `json:"audit_log_file,omitempty"`
}

// Load validates a service configuration and resolves paths relative to its file.
func Load(ctx context.Context, path string) (FileConfig, error) {
	config, dir, err := readConfig(ctx, path)
	if err != nil {
		return FileConfig{}, err
	}
	if err := ValidateFile(config); err != nil {
		return FileConfig{}, err
	}
	config.TLSCertFile = resolvePath(dir, config.TLSCertFile)
	config.TLSKeyFile = resolvePath(dir, config.TLSKeyFile)
	config.BearerTokenFile = resolvePath(dir, config.BearerTokenFile)
	config.ReferenceKeyFile = resolvePath(dir, config.ReferenceKeyFile)
	config.KSC.PasswordFile = resolvePath(dir, config.KSC.PasswordFile)
	if config.KSC.CAFile != "" {
		config.KSC.CAFile = resolvePath(dir, config.KSC.CAFile)
	}
	if config.AuditLogFile != "" {
		config.AuditLogFile = resolvePath(dir, config.AuditLogFile)
	}

	return config, nil
}

// LoadProbe resolves just the readiness address and public leaf. It never
// opens credential files or constructs a KSC client.
func LoadProbe(ctx context.Context, path string) (address, certPath string, err error) {
	cfg, dir, err := readConfig(ctx, path)
	if err != nil {
		return "", "", err
	}
	host, port, err := endpoint.SplitAddress(cfg.Listen)
	if err != nil {
		return "", "", errors.New("config field listen is invalid")
	}
	if strings.TrimSpace(cfg.TLSCertFile) == "" {
		return "", "", errors.New("config field tls_cert_file is required")
	}
	if addr, err := netip.ParseAddr(host); err == nil && addr.IsUnspecified() {
		host = "::1"
		if addr.Is4() {
			host = "127.0.0.1"
		}
	}
	return net.JoinHostPort(host, port), resolvePath(dir, cfg.TLSCertFile), nil
}

func readConfig(ctx context.Context, path string) (FileConfig, string, error) {
	if err := ctx.Err(); err != nil {
		return FileConfig{}, "", err
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return FileConfig{}, "", fmt.Errorf("resolve config path: %w", err)
	}
	dir := filepath.Dir(absolutePath)
	if err := secretfile.ValidateDirectory(ctx, dir); err != nil {
		return FileConfig{}, "", err
	}
	contents, err := secretfile.ReadTrusted(ctx, absolutePath)
	if err != nil {
		return FileConfig{}, "", fmt.Errorf("read config file: %w", err)
	}
	var cfg FileConfig
	if err := strictjson.Unmarshal(contents, &cfg); err != nil {
		return FileConfig{}, "", sanitizeDecodeError(err)
	}
	return cfg, dir, nil
}

func sanitizeDecodeError(err error) error {
	var validation *strictjson.ValidationError
	if errors.As(err, &validation) {
		path := validation.Path
		if path != "" {
			return fmt.Errorf("config.json field %s: %s", path, validation.Code)
		}
		return fmt.Errorf("config.json: %s", validation.Code)
	}

	return errors.New("config.json could not be decoded")
}

func ValidateFile(config FileConfig) error {
	required := []struct{ field, value string }{
		{"listen", config.Listen}, {"tls_cert_file", config.TLSCertFile}, {"tls_key_file", config.TLSKeyFile},
		{"operator_token_file", config.BearerTokenFile}, {"reference_key_file", config.ReferenceKeyFile},
		{"target_generation", config.TargetGeneration}, {"ksc.endpoint", config.KSC.Endpoint},
		{"ksc.account", config.KSC.Account}, {"ksc.password_file", config.KSC.PasswordFile},
	}
	for _, item := range required {
		// init supplies Go strings before JSON encoding, which would otherwise
		// silently substitute invalid bytes in the account or target.
		if !utf8.ValidString(item.value) {
			return fmt.Errorf("config field %s must be valid UTF-8", item.field)
		}
		if strings.TrimSpace(item.value) == "" {
			return fmt.Errorf("config field %s is required", item.field)
		}
	}
	if _, _, err := endpoint.SplitAddress(config.Listen); err != nil {
		return fmt.Errorf("config field listen is invalid")
	}
	if _, err := endpoint.Origin(config.KSC.Endpoint); err != nil {
		return fmt.Errorf("config field ksc.endpoint must be an HTTPS origin with an explicit port")
	}
	policy, err := config.Policy.ToCapabilityPolicy(config.TargetGeneration)
	if err != nil {
		return fmt.Errorf("config field policy: %w", err)
	}
	if policy.AllowsMutations() && strings.TrimSpace(config.AuditLogFile) == "" {
		return errors.New("config field audit_log_file is required when mutating operations are enabled")
	}
	if config.Limits == nil {
		return nil
	}
	return validateLimits(*config.Limits)
}

// RuntimeLimits holds the service budgets after strict file validation.
type RuntimeLimits struct {
	Client                  adapter.Limits
	ServerReadHeaderTimeout time.Duration
	ServerReadTimeout       time.Duration
	ServerWriteTimeout      time.Duration
	ShutdownTimeout         time.Duration
	AsyncActionMaxWait      time.Duration
	AsyncMaxInFlight        int
	TransferTimeout         time.Duration
	MaxUploadBytes          int64
	MaxDownloadBytes        int64
	MaxQueue                int
}

// Effective converts validated millisecond values into durations.
func (limits *LimitsConfig) Effective() RuntimeLimits {
	if limits == nil {
		limits = &LimitsConfig{}
	}
	ms := func(value *int, fallback int) time.Duration {
		return time.Duration(limitOr(value, fallback)) * time.Millisecond
	}
	i64 := func(value *int64, fallback int64) int64 {
		if value == nil {
			return fallback
		}
		return *value
	}
	return RuntimeLimits{
		Client: (adapter.Limits{
			Timeout:        ms(limits.OperationTimeoutMS, 0),
			CleanupTimeout: ms(limits.CleanupTimeoutMS, 0),
			MaxRows:        limitOr(limits.MaxRows, 0),
			MaxBytes:       int64(limitOr(limits.MaxBytes, 0)),
			MaxRPCs:        limitOr(limits.MaxRPCs, 0),
		}).WithDefaults(),
		ServerReadHeaderTimeout: ms(limits.ServerReadHeaderTimeoutMS, defaultReadHeaderTimeout),
		ServerReadTimeout:       ms(limits.ServerReadTimeoutMS, defaultReadTimeout),
		ServerWriteTimeout:      ms(limits.ServerWriteTimeoutMS, defaultWriteTimeout),
		ShutdownTimeout:         ms(limits.ShutdownTimeoutMS, defaultShutdownTimeout),
		AsyncActionMaxWait:      ms(limits.AsyncActionMaxWaitMS, defaultAsyncMaxWaitMS),
		AsyncMaxInFlight:        limitOr(limits.AsyncMaxInFlight, defaultAsyncMaxInFlight),
		TransferTimeout:         ms(limits.TransferTimeoutMS, defaultTransferTimeoutMS),
		MaxUploadBytes:          i64(limits.MaxUploadBytes, defaultMaxUploadBytes),
		MaxDownloadBytes:        i64(limits.MaxDownloadBytes, defaultMaxDownloadBytes),
		MaxQueue:                limitOr(limits.MaxQueue, defaultMaxQueue),
	}
}

func validateLimits(limits LimitsConfig) error {
	for _, field := range []struct {
		name  string
		value *int
	}{
		{"operation_timeout_ms", limits.OperationTimeoutMS}, {"cleanup_timeout_ms", limits.CleanupTimeoutMS},
		{"server_read_header_timeout_ms", limits.ServerReadHeaderTimeoutMS}, {"server_read_timeout_ms", limits.ServerReadTimeoutMS},
		{"server_write_timeout_ms", limits.ServerWriteTimeoutMS}, {"shutdown_timeout_ms", limits.ShutdownTimeoutMS},
		{"async_action_max_wait_ms", limits.AsyncActionMaxWaitMS}, {"async_max_in_flight", limits.AsyncMaxInFlight},
		{"transfer_timeout_ms", limits.TransferTimeoutMS},
		{"max_rows", limits.MaxRows}, {"max_bytes", limits.MaxBytes}, {"max_rpcs", limits.MaxRPCs},
	} {
		if field.value == nil {
			continue
		}
		if *field.value <= 0 {
			return fmt.Errorf("config field limits.%s must be positive", field.name)
		}
		if strings.HasSuffix(field.name, "_timeout_ms") && int64(*field.value) > math.MaxInt64/int64(time.Millisecond) {
			return fmt.Errorf("config field limits.%s exceeds the supported duration", field.name)
		}
	}
	for _, field := range []struct {
		name  string
		value *int64
	}{
		{"max_upload_bytes", limits.MaxUploadBytes},
		{"max_download_bytes", limits.MaxDownloadBytes},
	} {
		if field.value != nil && *field.value <= 0 {
			return fmt.Errorf("config field limits.%s must be positive", field.name)
		}
	}
	effective := limits.Effective()
	if effective.AsyncMaxInFlight > maxAsyncInFlightLimit {
		return fmt.Errorf("config field limits.async_max_in_flight exceeds maximum (%d)", maxAsyncInFlightLimit)
	}
	if effective.MaxQueue < 0 {
		return errors.New("config field limits.max_queue cannot be negative")
	}
	if effective.MaxQueue > maxQueueLimit {
		return fmt.Errorf("config field limits.max_queue exceeds maximum (%d)", maxQueueLimit)
	}
	if effective.Client.CleanupTimeout >= effective.Client.Timeout {
		return errors.New("config field limits.cleanup_timeout_ms must be shorter than operation_timeout_ms")
	}
	if effective.Client.Timeout > effective.ServerWriteTimeout-effective.Client.CleanupTimeout {
		return errors.New("config field limits.server_write_timeout_ms must cover operation and cleanup timeouts")
	}
	if defaultDrainTimeout*time.Millisecond > effective.ShutdownTimeout-effective.Client.CleanupTimeout || effective.ShutdownTimeout >= defaultStopGracePeriod*time.Millisecond {
		return errors.New("config field limits.shutdown_timeout_ms must cover drain and cleanup and remain below stop grace period")
	}
	return nil
}

func limitOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func resolvePath(directory, value string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Join(directory, value)
}
