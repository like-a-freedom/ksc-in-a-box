package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/config"
)

func TestRunInitCreatesPrivateIdentityAndCopiesCredentials(t *testing.T) {
	parent := t.TempDir()
	passwordPath := filepath.Join(parent, "reader-password")
	password := []byte("  reader pass with spaces  \n")
	if err := os.WriteFile(passwordPath, password, 0o600); err != nil {
		t.Fatal(err)
	}
	caPath := filepath.Join(parent, "ksc-ca.pem")
	caPEM := makeTestCAPEM(t)
	if err := os.WriteFile(caPath, caPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "adapter")
	if err := runCommand(t.Context(), []string{"init", "--dir", dir, "--endpoint", "https://ksc.example.invalid:13299", "--account", "reader", "--password-file", passwordPath, "--ca-file", caPath}, io.Discard); err != nil {
		t.Fatalf("runInit() = %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("directory mode = %04o, want 0700", info.Mode().Perm())
	}
	for _, name := range []string{"config.json", "ksc-password", "tls.key", "tls.crt", "ksc-ca.pem", "operator.token", "reference.key"} {
		path := filepath.Join(dir, name)
		fileInfo, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if fileInfo.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %04o, want 0600", name, fileInfo.Mode().Perm())
		}
	}
	for _, name := range []string{"operator.token", "reference.key"} {
		encoded, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := base64.RawURLEncoding.DecodeString(string(encoded))
		if err != nil || len(decoded) != 32 {
			t.Errorf("%s is not unpadded base64url for 32 random bytes: len=%d err=%v", name, len(decoded), err)
		}
	}
	copiedPassword, err := os.ReadFile(filepath.Join(dir, "ksc-password"))
	if err != nil || string(copiedPassword) != "  reader pass with spaces  " {
		t.Fatalf("copied password = %q, err=%v", copiedPassword, err)
	}
	copiedCA, err := os.ReadFile(filepath.Join(dir, "ksc-ca.pem"))
	if err != nil || string(copiedCA) != string(caPEM) {
		t.Fatalf("copied CA differs from source: err=%v", err)
	}
	certPEM, err := os.ReadFile(filepath.Join(dir, "tls.crt"))
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	if block == nil {
		t.Fatal("generated certificate is not PEM")
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	if cert.IsCA || cert.KeyUsage&x509.KeyUsageCertSign != 0 {
		t.Error("generated HTTPS leaf also has certificate signing authority")
	}
	if cert.VerifyHostname("localhost") != nil || cert.VerifyHostname("127.0.0.1") != nil || cert.VerifyHostname("::1") != nil {
		t.Fatalf("generated certificate SANs are incomplete: DNS=%v IP=%v", cert.DNSNames, cert.IPAddresses)
	}
	configBytes, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg config.FileConfig
	if err := json.Unmarshal(configBytes, &cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(t.Context(), filepath.Join(dir, "config.json")); err != nil {
		t.Fatalf("generated config does not pass strict loader: %v", err)
	}
	if cfg.Listen != "127.0.0.1:8443" {
		t.Errorf("default listener = %q, want loopback only", cfg.Listen)
	}
	if cfg.KSC.Account != "reader" || cfg.KSC.Endpoint != "https://ksc.example.invalid:13299" || cfg.KSC.CAFile != "ksc-ca.pem" {
		t.Fatalf("generated config did not retain init inputs: %+v", cfg.KSC)
	}
}

func TestInitExplicitListener(t *testing.T) {
	for _, tc := range []struct {
		listen string
		valid  bool
	}{
		{listen: "0.0.0.0:8443", valid: true},
		{listen: "[::1]:9443", valid: true},
		{listen: "host:0"},
		{listen: ":8443"},
		{listen: "https://example.invalid:8443"},
	} {
		t.Run(tc.listen, func(t *testing.T) {
			root := t.TempDir()
			dir, pass := filepath.Join(root, "adapter"), filepath.Join(root, "password")
			if err := os.WriteFile(pass, []byte("secret"), 0o600); err != nil {
				t.Fatal(err)
			}
			err := runCommand(t.Context(), []string{
				"init", "--dir", dir, "--listen", tc.listen, "--endpoint", "https://example.invalid:13299",
				"--account", "reader", "--password-file", pass,
			}, io.Discard)
			if !tc.valid {
				if err == nil {
					t.Fatal("invalid listen address was accepted")
				}
				if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
					t.Fatal("invalid listener left partial state")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(t.Context(), filepath.Join(dir, "config.json"))
			if err != nil || cfg.Listen != tc.listen {
				t.Fatalf("listen = %q, want %q, error = %v", cfg.Listen, tc.listen, err)
			}
		})
	}
}

func TestRunInitRefusesExistingDirectoryWithoutOverwrite(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "existing")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "keep")
	if err := os.WriteFile(marker, []byte("unchanged"), 0o600); err != nil {
		t.Fatal(err)
	}
	passwordPath := filepath.Join(parent, "password")
	if err := os.WriteFile(passwordPath, []byte("password"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := runCommand(t.Context(), []string{"init", "--dir", dir, "--endpoint", "https://ksc.example.invalid:13299", "--account", "reader", "--password-file", passwordPath}, io.Discard)
	if err == nil {
		t.Fatal("runInit overwrote an existing destination")
	}
	got, err := os.ReadFile(marker)
	if err != nil || string(got) != "unchanged" {
		t.Fatalf("existing marker changed: %q, err=%v", got, err)
	}
}

func makeTestCAPEM(t *testing.T) []byte {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test KSC CA"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestInitRejectsInvalidUTF8BeforePersistingCredentials(t *testing.T) {
	for _, tc := range []struct{ name, user, password string }{
		{name: "account", user: "reader\xff", password: "pass"},
		{name: "password", user: "reader", password: "pass\xff"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			dir, pass := filepath.Join(parent, "adapter"), filepath.Join(parent, "password")
			if err := os.WriteFile(pass, []byte(tc.password), 0o600); err != nil {
				t.Fatal(err)
			}
			err := runCommand(t.Context(), []string{"init", "--dir", dir, "--endpoint", "https://ksc.example.invalid:13299", "--account", tc.user, "--password-file", pass}, io.Discard)
			if err == nil {
				t.Error("init accepted invalid UTF-8")
			}
			if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("unexpected output directory: %v", err)
			}
		})
	}
}
