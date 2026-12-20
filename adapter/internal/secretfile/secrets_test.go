package secretfile

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestReadSecretFileModesAndSymlinks(t *testing.T) {
	for _, mode := range []os.FileMode{0o400, 0o600} {
		t.Run(mode.String(), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "secret")
			if err := os.WriteFile(path, []byte("secret-value"), mode); err != nil {
				t.Fatal(err)
			}
			got, err := ReadFile(t.Context(), path, Policy{UID: os.Getuid(), GID: os.Getgid(), CheckACL: func(int) error { return nil }})
			if err != nil || string(got) != "secret-value" {
				t.Fatalf("ReadFile() = %q, %v", got, err)
			}
		})
	}

	for _, mode := range []os.FileMode{0o644, 0o620} {
		t.Run("reject-"+mode.String(), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "secret")
			if err := os.WriteFile(path, []byte("do-not-leak-this-secret"), mode); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
			_, err := ReadFile(t.Context(), path, Policy{UID: os.Getuid(), GID: os.Getgid(), CheckACL: func(int) error { return nil }})
			if err == nil || strings.Contains(err.Error(), "do-not-leak-this-secret") {
				t.Fatalf("insecure file error = %v", err)
			}
		})
	}

	t.Run("reject-symlink", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "target")
		if err := os.WriteFile(target, []byte("secret-value"), 0o600); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "link")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		_, err := ReadFile(t.Context(), link, Policy{UID: os.Getuid(), GID: os.Getgid(), CheckACL: func(int) error { return nil }})
		if err == nil {
			t.Fatal("symlinked secret was accepted")
		}
	})
}

func TestValidateSecretOwnerAndACL(t *testing.T) {
	policy := Policy{UID: 65532, GID: 65532}
	rootGroupMount := syscall.Stat_t{Uid: 0, Gid: 65532, Mode: syscall.S_IFREG | 0o440}
	if err := ValidateStat(&rootGroupMount, policy); err != nil {
		t.Fatalf("root:GID 0440 mount rejected without group lookup: %v", err)
	}
	if !RequiresACL(&rootGroupMount) {
		t.Fatal("root:GID 0440 mount did not require ACL inspection")
	}
	for _, aclErr := range []error{syscall.EOPNOTSUPP, syscall.ENOTSUP} {
		if err := CheckACL(aclErr); err != nil {
			t.Errorf("unsupported ACL check %v returned %v", aclErr, err)
		}
	}
	if err := CheckACL(errors.New("ACL grants access to unauthorized uid")); err == nil {
		t.Fatal("unauthorized ACL entry was accepted")
	}
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	policy = Policy{UID: os.Getuid(), GID: os.Getgid(), CheckACL: func(int) error {
		called = true
		return syscall.EOPNOTSUPP
	}}
	if _, err := ReadFile(t.Context(), path, policy); err != nil || !called {
		t.Fatalf("unsupported ACL check should allow file and run checker: called=%v err=%v", called, err)
	}
	policy.CheckACL = func(int) error { return errors.New("unauthorized ACL entry") }
	if _, err := ReadFile(t.Context(), path, policy); err == nil {
		t.Fatal("unauthorized ACL entry was accepted")
	}
}

func TestLoadTLSKeyPairUsesValidatedSecretBytes(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath := filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		dns  []string
		ok   bool
	}{
		{name: "DNS name", dns: []string{"localhost"}, ok: true},
		{name: "wildcard DNS name", dns: []string{"*.example.invalid"}, ok: true},
		{name: "common name only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			template := &x509.Certificate{
				SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
				DNSNames: tc.dns, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
				KeyUsage: x509.KeyUsageDigitalSignature,
			}
			der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
			if err != nil {
				t.Fatal(err)
			}
			certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
			if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
				t.Fatal(err)
			}
			_, err = LoadTLSKeyPair(t.Context(), certPath, keyPath, RuntimePolicy())
			if (err == nil) != tc.ok {
				t.Fatalf("LoadTLSKeyPair() = %v, want valid=%t", err, tc.ok)
			}
		})
	}
}

func TestReadRejectsFIFOWithoutWaitingForAWriter(t *testing.T) {
	for _, kind := range []string{"secret", "public"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "fifo")
			if err := syscall.Mkfifo(path, 0o600); err != nil {
				t.Fatal(err)
			}
			result := make(chan error, 1)
			go func() {
				if kind == "secret" {
					_, err := ReadFile(t.Context(), path, RuntimePolicy())
					result <- err
				} else {
					_, err := ReadTrusted(t.Context(), path)
					result <- err
				}
			}()
			select {
			case err := <-result:
				if err == nil {
					t.Fatal("accepted FIFO")
				}
			case <-time.After(500 * time.Millisecond):
				// Unblock a regressed reader before joining it.
				fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NONBLOCK, 0)
				if err != nil {
					t.Fatal(err)
				}
				if err := <-result; err == nil {
					t.Error("accepted FIFO after writer appeared")
				}
				if err := syscall.Close(fd); err != nil {
					t.Fatal(err)
				}
				t.Fatal("opening FIFO blocked startup")
			}
		})
	}
}
