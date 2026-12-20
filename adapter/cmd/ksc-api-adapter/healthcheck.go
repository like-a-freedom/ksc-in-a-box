package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/config"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/secretfile"
)

const healthcheckTimeout = 5 * time.Second

func runHealthcheck(ctx context.Context, args []string, output io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, healthcheckTimeout)
	defer cancel()
	options, err := parseOptions(args, "healthcheck", output)
	if err != nil {
		return err
	}
	address, certPath, err := config.LoadProbe(ctx, options.path)
	if err != nil {
		return err
	}
	certificatePEM, err := secretfile.ReadTrusted(ctx, certPath)
	if err != nil {
		return fmt.Errorf("read configured TLS certificate: %w", err)
	}
	probeTLS, err := pinnedTLS(certificatePEM)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+address+"/readyz", nil)
	if err != nil {
		return errors.New("could not create readiness request")
	}
	transport := &http.Transport{
		Proxy:           nil,
		TLSClientConfig: probeTLS,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport:     transport,
		Timeout:       healthcheckTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(request)
	if err != nil {
		return errors.New("HTTPS readiness check failed")
	}
	if closeErr := response.Body.Close(); closeErr != nil {
		return fmt.Errorf("close readiness response: %w", closeErr)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("readiness endpoint returned HTTP %d", response.StatusCode)
	}
	return nil
}

// Use the configured leaf as the sole trust anchor. A remote operator-issued
// certificate may have no loopback SAN, so verify a configured name and also
// require an exact leaf match, even if the configured certificate is a CA.
func pinnedTLS(certificatePEM []byte) (*tls.Config, error) {
	leaf, name, err := secretfile.ServerLeaf(certificatePEM)
	if err != nil {
		return nil, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	return &tls.Config{
		MinVersion: tls.VersionTLS12, RootCAs: roots, ServerName: name,
		VerifyConnection: func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 || !state.PeerCertificates[0].Equal(leaf) {
				return errors.New("peer TLS certificate does not match configured certificate")
			}
			return nil
		},
	}, nil
}
