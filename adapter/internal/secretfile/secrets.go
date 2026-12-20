package secretfile

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"
)

const MaxBytes = 1 << 20

// Policy describes which owners may hold runtime secrets. CheckACL is
// called with the already-open file descriptor when the platform provides an
// ACL inspector. Unsupported ACL metadata is treated as absent.
type Policy struct {
	UID      int
	GID      int
	CheckACL func(fd int) error
}

func RuntimePolicy() Policy {
	policy := Policy{UID: os.Getuid(), GID: os.Getgid()}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		policy.CheckACL = func(fd int) error { return checkFileACL(fd, policy.UID, policy.GID, true) }
	}
	return policy
}

// ReadFile validates permissions and ACLs on the same descriptor it reads.
func ReadFile(ctx context.Context, path string, policy Policy) ([]byte, error) {
	return readRegular(ctx, path, policy.validate)
}

func (policy Policy) validate(fd int, stat *syscall.Stat_t) error {
	if err := ValidateStat(stat, policy); err != nil {
		return err
	}
	if RequiresACL(stat) && policy.CheckACL == nil {
		return errors.New("root-owned 0440 secret requires an ACL inspector")
	}
	if policy.CheckACL != nil {
		if err := CheckACL(policy.CheckACL(fd)); err != nil {
			return fmt.Errorf("secret file ACL is not allowed: %w", err)
		}
	}
	return nil
}

// ReadTrusted reads a configuration or public certificate. Both may be readable
// by other users, but only the runtime user or root may modify them.
func ReadTrusted(ctx context.Context, path string) ([]byte, error) {
	return readRegular(ctx, path, validateIntegrity)
}

// ValidateDirectory checks the immediate config directory for file
// replacement rights. Its ancestors remain the operator's responsibility.
func ValidateDirectory(ctx context.Context, path string) (resultErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("open config directory: %w", err)
	}
	defer func() {
		if err := syscall.Close(fd); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close config directory: %w", err))
		}
	}()
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect config directory: %w", err)
	}
	return validateIntegrity(fd, &stat)
}

func validateIntegrity(fd int, stat *syscall.Stat_t) error {
	if stat.Mode&0o022 != 0 || stat.Uid != 0 && int(stat.Uid) != os.Getuid() {
		return errors.New("owner or permissions are unsafe")
	}
	return CheckACL(checkFileACL(fd, os.Getuid(), os.Getgid(), false))
}

func readRegular(ctx context.Context, path string, validate func(int, *syscall.Stat_t) error) (content []byte, resultErr error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// O_NONBLOCK prevents waiting on a FIFO before fstat can reject it.
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	file := os.NewFile(uintptr(fd), "input")
	if file == nil {
		return nil, errors.Join(errors.New("create file handle"), syscall.Close(fd))
	}
	defer func() {
		if err := file.Close(); err != nil {
			content = nil
			resultErr = errors.Join(resultErr, fmt.Errorf("close file: %w", err))
		}
	}()
	var stat syscall.Stat_t
	if err := syscall.Fstat(fd, &stat); err != nil {
		return nil, fmt.Errorf("inspect file: %w", err)
	}
	if stat.Mode&syscall.S_IFMT != syscall.S_IFREG {
		return nil, errors.New("expected a regular file")
	}
	if err := validate(fd, &stat); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	content, err = io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	if len(content) > MaxBytes {
		return nil, errors.New("file exceeds the 1 MiB limit")
	}
	return content, nil
}

func RequiresACL(stat *syscall.Stat_t) bool {
	return stat != nil && stat.Uid == 0 && stat.Mode&0o777 == 0o440
}

func ValidateStat(stat *syscall.Stat_t, policy Policy) error {
	if stat == nil || stat.Mode&syscall.S_IFMT != syscall.S_IFREG {
		return errors.New("secret file must be a regular file")
	}
	permissions := stat.Mode & 0o777
	if permissions&0o007 != 0 || permissions&0o020 != 0 {
		return errors.New("secret file permissions are too broad")
	}
	ownedByRuntime := int(stat.Uid) == policy.UID && (permissions == 0o400 || permissions == 0o600)
	containerMount := stat.Uid == 0 && int(stat.Gid) == policy.GID && permissions == 0o440
	if !ownedByRuntime && !containerMount {
		return errors.New("secret file owner or permissions are not allowed")
	}
	return nil
}

func CheckACL(err error) error {
	if errors.Is(err, syscall.EOPNOTSUPP) || errors.Is(err, syscall.ENOTSUP) {
		return nil
	}
	return err
}

// ServerLeaf returns the configured leaf and a SAN for the pinned local
// readiness check. Serving must reject a pair that the probe cannot use.
func ServerLeaf(certificate []byte) (*x509.Certificate, string, error) {
	block, _ := pem.Decode(certificate)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, "", errors.New("configured TLS certificate is missing")
	}
	leaf, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, "", errors.New("configured TLS leaf certificate is invalid")
	}
	for _, ip := range leaf.IPAddresses {
		if name := ip.String(); leaf.VerifyHostname(name) == nil {
			return leaf, name, nil
		}
	}
	for _, name := range leaf.DNSNames {
		if suffix, wildcard := strings.CutPrefix(name, "*."); wildcard {
			name = "probe." + suffix
		}
		if name != "" && leaf.VerifyHostname(name) == nil {
			return leaf, name, nil
		}
	}
	return nil, "", errors.New("configured TLS certificate requires a DNS or IP subject alternative name")
}

// LoadTLSKeyPair parses only the bytes read from validated descriptors.
func LoadTLSKeyPair(ctx context.Context, certPath, keyPath string, policy Policy) (tls.Certificate, error) {
	certificate, err := ReadTrusted(ctx, certPath)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("read TLS certificate: %w", err)
	}
	privateKey, err := ReadFile(ctx, keyPath, policy)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("read TLS private key: %w", err)
	}
	keyPair, err := tls.X509KeyPair(certificate, privateKey)
	if err != nil {
		return tls.Certificate{}, errors.New("invalid or mismatched TLS key pair")
	}
	leaf, name, err := ServerLeaf(certificate)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyPair.Leaf = leaf
	// Trust the configured leaf itself, but still enforce validity and server EKU.
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: name}); err != nil {
		return tls.Certificate{}, errors.New("TLS leaf certificate is not valid for server use")
	}
	return keyPair, nil
}

// WriteNew checks inherited permissions before any bytes reach a new private
// file. A write, sync or close failure removes only the file created here.
func WriteNew(ctx context.Context, path string, contents []byte) (resultErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	const mode = 0o600
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer func() {
		if err := file.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close file: %w", err))
		}
		if resultErr != nil {
			resultErr = errors.Join(resultErr, os.Remove(path))
		}
	}()
	if err := file.Chmod(mode); err != nil {
		return fmt.Errorf("set file permissions: %w", err)
	}
	var stat syscall.Stat_t
	fd := int(file.Fd())
	if err := syscall.Fstat(fd, &stat); err != nil {
		return fmt.Errorf("inspect new file: %w", err)
	}
	if err := RuntimePolicy().validate(fd, &stat); err != nil {
		return err
	}
	written, err := file.Write(contents)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	if written != len(contents) {
		return io.ErrShortWrite
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync file: %w", err)
	}
	return nil
}
