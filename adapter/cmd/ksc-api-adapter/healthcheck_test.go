package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunHealthcheckPinsConfiguredLeafAndNeverReadsSecrets(t *testing.T) {
	certPEM, cert, keyPEM := makeIssuedTestLeaf(t)
	configDir := t.TempDir()
	certPath := filepath.Join(configDir, "leaf.crt")
	if err := os.WriteFile(certPath, certPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	if cert.IsCA || len(cert.DNSNames) != 1 || cert.DNSNames[0] != "adapter.example.com" {
		t.Fatalf("test leaf certificate shape is wrong: IsCA=%v DNS=%v", cert.IsCA, cert.DNSNames)
	}
	var remote string
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	remote = listener.Addr().String()
	var ready atomic.Bool
	ready.Store(true)
	requests := make(chan string, 2)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.RemoteAddr
		if r.URL.Path != "/readyz" {
			http.NotFound(w, r)
			return
		}
		if !ready.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})}
	tlsListener := tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{loadPEMCertificate(t, certPEM, keyPEM)}, MinVersion: tls.VersionTLS12})
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(tlsListener) }()
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close healthcheck test server: %v", err)
		}
		if serveErr := <-serveDone; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			t.Errorf("healthcheck test server stopped unexpectedly: %v", serveErr)
		}
	})
	_, port, err := net.SplitHostPort(remote)
	if err != nil {
		t.Fatal(err)
	}
	writeHealthcheckConfig(t, configDir, "0.0.0.0:"+port, "leaf.crt")
	if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(configDir, "config.json")}, io.Discard); err != nil {
		t.Fatalf("runHealthcheck() = %v", err)
	}
	select {
	case addr := <-requests:
		host, _, err := net.SplitHostPort(addr)
		if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
			t.Fatalf("healthcheck peer address %q is not loopback", addr)
		}
	case <-time.After(time.Second):
		t.Fatal("healthcheck did not send /readyz")
	}
	ready.Store(false)
	if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(configDir, "config.json")}, io.Discard); err == nil {
		t.Fatal("503 /readyz was accepted")
	}
	writeHealthcheckConfig(t, configDir, "127.0.0.1:99999", "leaf.crt")
	if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(configDir, "config.json")}, io.Discard); err == nil {
		t.Fatal("out-of-range port was accepted by healthcheck")
	}
}

func TestRunHealthcheckRejectsRedirect(t *testing.T) {
	certPEM, _, keyPEM := makeIssuedTestLeaf(t)
	configDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(configDir, "leaf.crt"), certPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	targetListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	targetServer := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })}
	targetDone := make(chan error, 1)
	go func() { targetDone <- targetServer.Serve(targetListener) }()
	t.Cleanup(func() {
		if err := targetServer.Close(); err != nil {
			t.Errorf("close target test server: %v", err)
		}
		if serveErr := <-targetDone; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			t.Errorf("target test server stopped unexpectedly: %v", serveErr)
		}
	})
	redirectListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	redirectServer := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://"+targetListener.Addr().String()+"/readyz", http.StatusFound)
	})}
	tlsListener := tls.NewListener(redirectListener, &tls.Config{Certificates: []tls.Certificate{loadPEMCertificate(t, certPEM, keyPEM)}, MinVersion: tls.VersionTLS12})
	redirectDone := make(chan error, 1)
	go func() { redirectDone <- redirectServer.Serve(tlsListener) }()
	t.Cleanup(func() {
		if err := redirectServer.Close(); err != nil {
			t.Errorf("close redirect test server: %v", err)
		}
		if serveErr := <-redirectDone; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			t.Errorf("redirect test server stopped unexpectedly: %v", serveErr)
		}
	})
	writeHealthcheckConfig(t, configDir, redirectListener.Addr().String(), "leaf.crt")
	if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(configDir, "config.json")}, io.Discard); err == nil {
		t.Fatal("healthcheck followed a redirect from /readyz")
	}
}

func TestRunHealthcheckRejectsDifferentLeafCertificate(t *testing.T) {
	pinnedPEM, _, _ := makeIssuedTestLeaf(t)
	otherPEM, _, otherKey := makeIssuedTestLeaf(t)
	configDir := t.TempDir()
	certPath := filepath.Join(configDir, "leaf.crt")
	if err := os.WriteFile(certPath, pinnedPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })}
	tlsListener := tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{loadPEMCertificate(t, otherPEM, otherKey)}, MinVersion: tls.VersionTLS12})
	done := make(chan error, 1)
	go func() { done <- server.Serve(tlsListener) }()
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Errorf("close mismatch test server: %v", err)
		}
		if serveErr := <-done; serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			t.Errorf("mismatch test server stopped unexpectedly: %v", serveErr)
		}
	})
	port := listener.Addr().(*net.TCPAddr).Port
	writeHealthcheckConfig(t, configDir, net.JoinHostPort("0.0.0.0", strconv.Itoa(port)), "leaf.crt")
	if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(configDir, "config.json")}, io.Discard); err == nil {
		t.Fatal("healthcheck accepted a TLS leaf different from configured certificate")
	}
}

func writeHealthcheckConfig(t *testing.T, dir, listen, certFile string) {
	t.Helper()
	config := map[string]any{
		"listen": listen, "tls_cert_file": certFile, "tls_key_file": "missing-private-key",
		"operator_token_file": "missing-operator-token", "reference_key_file": "missing-reference-key",
		"target_generation": "test-generation",
		"ksc":               map[string]any{"endpoint": "https://ksc.example.invalid:13299", "account": "reader", "password_file": "missing-password"},
	}
	contents, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeIssuedTestLeaf(t *testing.T) ([]byte, *x509.Certificate, []byte) {
	t.Helper()
	return makeIssuedTestLeafAt(t, time.Now())
}

func makeIssuedTestLeafAt(t *testing.T, now time.Time) ([]byte, *x509.Certificate, []byte) {
	t.Helper()
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	leafKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	caTemplate := &x509.Certificate{SerialNumber: big.NewInt(10), Subject: pkix.Name{CommonName: "Operator CA"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	leafTemplate := &x509.Certificate{SerialNumber: big.NewInt(11), Subject: pkix.Name{CommonName: "adapter.example.com"}, DNSNames: []string{"adapter.example.com"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, mustParseCertificate(t, caDER), &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(leafDER)
	if err != nil {
		t.Fatal(err)
	}
	caCert := mustParseCertificate(t, caDER)
	roots := x509.NewCertPool()
	roots.AddCert(caCert)
	if _, err := cert.Verify(x509.VerifyOptions{CurrentTime: now, Roots: roots, DNSName: "adapter.example.com", KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}); err != nil {
		t.Fatalf("test leaf is not a CA-signed server certificate: %v", err)
	}
	chain := append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})...)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(leafKey)})
	return chain, cert, keyPEM
}

func mustParseCertificate(t *testing.T, der []byte) *x509.Certificate {
	t.Helper()
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func loadPEMCertificate(t *testing.T, certificate, privateKey []byte) tls.Certificate {
	t.Helper()
	keyPair, err := tls.X509KeyPair(certificate, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	return keyPair
}

func TestHealthcheckRejectsInvalidCertificateDates(t *testing.T) {
	for _, tc := range []struct {
		name   string
		offset time.Duration
	}{{"expired", -2 * time.Hour}, {"future", 2 * time.Hour}} {
		t.Run(tc.name, func(t *testing.T) {
			chain, _, key := makeIssuedTestLeafAt(t, time.Now().Add(tc.offset))
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "leaf.crt"), chain, 0o600); err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
			srv.TLS = &tls.Config{Certificates: []tls.Certificate{loadPEMCertificate(t, chain, key)}, MinVersion: tls.VersionTLS12}
			srv.StartTLS()
			defer srv.Close()
			writeHealthcheckConfig(t, dir, srv.Listener.Addr().String(), "leaf.crt")
			if err := runCommand(t.Context(), []string{"healthcheck", "--config", filepath.Join(dir, "config.json")}, io.Discard); err == nil {
				t.Fatal("readiness accepted a certificate outside its validity interval")
			}
		})
	}
}

func TestExplicitKSCTrustReplacesSystemRoots(t *testing.T) {
	chain, _, _ := makeIssuedTestLeaf(t)
	path := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(path, chain, 0o600); err != nil {
		t.Fatal(err)
	}
	want := x509.NewCertPool()
	if !want.AppendCertsFromPEM(chain) {
		t.Fatal("invalid fixture")
	}
	got, err := loadKSCTrust(t.Context(), path)
	if err != nil || !want.Equal(got) {
		t.Fatalf("explicit trust bundle included additional roots, err=%v", err)
	}
}
