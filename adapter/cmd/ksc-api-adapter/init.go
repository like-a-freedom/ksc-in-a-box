package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/config"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/secretfile"
)

func runInit(ctx context.Context, args []string, output io.Writer) (resultErr error) {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	dir := flags.String("dir", "./adapter", "destination directory")
	listen := flags.String("listen", "127.0.0.1:8443", "HTTPS listen address (host:port)")
	endpoint := flags.String("endpoint", "", "KSC HTTPS origin")
	account := flags.String("account", "", "restricted KSC account")
	passwordPath := flags.String("password-file", "", "single-line password file")
	caPath := flags.String("ca-file", "", "verified KSC CA certificate bundle")
	if err := parseFlags(flags, args, output); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("init accepts options only")
	}
	if strings.TrimSpace(*dir) == "" || strings.TrimSpace(*endpoint) == "" || strings.TrimSpace(*account) == "" || strings.TrimSpace(*passwordPath) == "" {
		return errors.New("init requires --dir, --endpoint, --account and --password-file")
	}
	password, err := secretfile.ReadFile(ctx, *passwordPath, secretfile.RuntimePolicy())
	if err != nil {
		return fmt.Errorf("read --password-file: %w", err)
	}
	password, err = singleLinePassword(password)
	if err != nil {
		return err
	}
	var ca []byte
	if *caPath != "" {
		ca, err = secretfile.ReadTrusted(ctx, *caPath)
		if err != nil {
			return fmt.Errorf("read --ca-file: %w", err)
		}
		if !x509.NewCertPool().AppendCertsFromPEM(ca) {
			return errors.New("--ca-file contains no PEM certificates")
		}
	}
	cfg := config.FileConfig{
		Listen: *listen, TLSCertFile: "tls.crt", TLSKeyFile: "tls.key",
		BearerTokenFile: "operator.token", ReferenceKeyFile: "reference.key", KSC: config.KSCFileConfig{
			Endpoint: *endpoint, Account: *account, PasswordFile: "ksc-password",
		},
	}
	if *caPath != "" {
		cfg.KSC.CAFile = "ksc-ca.pem"
	}
	var generation [16]byte
	if _, err := rand.Read(generation[:]); err != nil {
		return fmt.Errorf("generate target identity: %w", err)
	}
	cfg.TargetGeneration = base64.RawURLEncoding.EncodeToString(generation[:])
	if err := config.ValidateFile(cfg); err != nil {
		return err
	}
	operatorToken, err := randomSecretText()
	if err != nil {
		return err
	}
	referenceKey, err := randomSecretText()
	if err != nil {
		return err
	}
	certificate, privateKey, err := newLocalTLSCertificate()
	if err != nil {
		return err
	}
	configBytes, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode generated configuration: %w", err)
	}
	configBytes = append(configBytes, '\n')
	createdDir, err := filepath.Abs(*dir)
	if err != nil {
		return fmt.Errorf("resolve destination directory: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Mkdir(createdDir, 0o700); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}
	files := []struct {
		name string
		data []byte
	}{
		{"operator.token", []byte(operatorToken)}, {"reference.key", []byte(referenceKey)},
		{"tls.crt", certificate}, {"tls.key", privateKey}, {"ksc-password", password},
		{"ksc-ca.pem", ca}, {"config.json", configBytes},
	}
	created := make([]string, 0, len(files))
	defer func() {
		if resultErr == nil {
			return
		}
		// Never recursively delete an unexpected file in the new directory.
		for _, name := range created {
			if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
				resultErr = errors.Join(resultErr, fmt.Errorf("remove generated file: %w", err))
			}
		}
		if err := os.Remove(createdDir); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("remove partial destination directory: %w", err))
		}
	}()
	if err := secretfile.ValidateDirectory(ctx, createdDir); err != nil {
		return fmt.Errorf("check destination directory: %w", err)
	}
	for _, file := range files {
		if file.data == nil {
			continue
		}
		path := filepath.Join(createdDir, file.name)
		if err := secretfile.WriteNew(ctx, path, file.data); err != nil {
			return fmt.Errorf("write generated %s: %w", file.name, err)
		}
		created = append(created, path)
	}
	return nil
}

func singleLinePassword(password []byte) ([]byte, error) {
	password = bytes.TrimSuffix(password, []byte("\n"))
	password = bytes.TrimSuffix(password, []byte("\r"))
	if len(password) == 0 || !utf8.Valid(password) || bytes.ContainsAny(password, "\r\n") {
		return nil, errors.New("password file must contain one non-empty UTF-8 line")
	}
	return append([]byte(nil), password...), nil
}

func randomSecretText() (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate random secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func newLocalTLSCertificate() ([]byte, []byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate local TLS key: %w", err)
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, nil, fmt.Errorf("generate local TLS certificate serial: %w", err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "ksc-api-adapter"},
		NotBefore:    now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, nil, fmt.Errorf("create local TLS certificate: %w", err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, fmt.Errorf("encode local TLS key: %w", err)
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	privateKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	return certificate, privateKey, nil
}
