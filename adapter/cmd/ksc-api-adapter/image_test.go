//go:build live

package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/x509"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const containerListen = "0.0.0.0:8443"

// TestContainerImage requires a locally built image, but never a KSC account.
func TestContainerImage(t *testing.T) {
	image := os.Getenv("KSC_TEST_IMAGE")
	if image == "" {
		t.Skip("set KSC_TEST_IMAGE to check a local image with Docker")
	}
	candidate := localImage(t, image)
	t.Run("active_shutdown", candidate.checkShutdown)
	for _, tc := range []struct {
		name, diagnostic string
		prepare          func(t *testing.T, dir string) error
	}{
		{name: "public_token", diagnostic: "operator_token_file", prepare: func(_ *testing.T, dir string) error {
			return os.Chmod(filepath.Join(dir, "operator.token"), 0o644)
		}},
		{name: "nonroot_group_readable_token", diagnostic: "operator_token_file", prepare: func(_ *testing.T, dir string) error {
			return os.Chmod(filepath.Join(dir, "operator.token"), 0o440)
		}},
		{name: "missing_password", diagnostic: "ksc.password_file", prepare: func(_ *testing.T, dir string) error {
			return os.Remove(filepath.Join(dir, "ksc-password"))
		}},
		{name: "expired_leaf", diagnostic: "TLS configuration", prepare: func(t *testing.T, dir string) error {
			t.Helper()
			chain, _, key := makeIssuedTestLeafAt(t, time.Now().Add(-2*time.Hour))
			if err := os.WriteFile(filepath.Join(dir, "tls.crt"), chain, 0o600); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(dir, "tls.key"), key, 0o600)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := offlineConfig(t)
			if err := tc.prepare(t, cfg); err != nil {
				t.Fatal(err)
			}
			id := candidate.createService(t, imageMount{dir: cfg}, "bridge")
			docker(t.Context(), t, nil, "start", id)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			code := docker(ctx, t, nil, "wait", id)
			logs := docker(ctx, t, nil, "logs", id)
			if strings.TrimSpace(string(code)) != "1" || !bytes.Contains(logs, []byte(tc.diagnostic)) || bytes.Contains(logs, []byte("service_started")) {
				t.Fatalf("invalid %s did not fail before startup", tc.diagnostic)
			}
		})
	}
	for _, tc := range []struct {
		name      string
		rootOwned bool
	}{
		{name: "owner_read_only"},
		{name: "root_owned_group_readable", rootOwned: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := offlineConfig(t)
			if err := os.Chmod(filepath.Join(cfg, "operator.token"), 0o400); err != nil {
				t.Fatal(err)
			}
			id := candidate.createService(t, imageMount{dir: cfg, rootOwned: tc.rootOwned}, "bridge")
			_, stop := startContainer(t, id, new(bytes.Buffer))
			stop()
		})
	}
	t.Run("upstream_tls_failure", candidate.checkUpstreamFailure)
}

func (image testImage) checkUpstreamFailure(t *testing.T) {
	t.Helper()
	cfg := offlineConfig(t)
	id := image.createService(t, imageMount{dir: cfg}, "bridge")
	bundle := docker(t.Context(), t, nil, "cp", id+":/etc/ssl/certs/ca-certificates.crt", "-")
	reader := tar.NewReader(bytes.NewReader(bundle))
	if _, err := reader.Next(); err != nil {
		t.Fatal(err)
	}
	pem, err := io.ReadAll(reader)
	if err != nil || !x509.NewCertPool().AppendCertsFromPEM(pem) {
		t.Fatal("image has no usable system CA bundle")
	}
	var logs bytes.Buffer
	listen, stop := startContainer(t, id, &logs)
	client := liveHTTPClient(t, cfg)
	roots := "https://" + listen + "/v1/groups/roots"
	token := liveFile(t, cfg, "operator.token")
	liveRequest(t, client, http.MethodGet, roots, "", nil, http.StatusUnauthorized)
	// The configured upstream is this container's own untrusted TLS leaf.
	// An authenticated operation must fail without taking down local probes.
	liveRequest(t, client, http.MethodGet, roots, string(token), nil, http.StatusBadGateway)
	docker(t.Context(), t, nil, "exec", id, "/ksc-api-adapter", "healthcheck")
	stop()
	if !bytes.Contains(logs.Bytes(), []byte(`"msg":"https_server_error"`)) {
		t.Error("upstream TLS did not reject the self-signed certificate")
	}
	for _, secret := range [][]byte{token, liveFile(t, cfg, "reference.key"), liveFile(t, cfg, "ksc-password")} {
		if bytes.Contains(logs.Bytes(), secret) {
			t.Fatal("container logs exposed a credential")
		}
	}
}

func offlineConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	password := filepath.Join(dir, "test-password")
	if err := os.WriteFile(password, []byte("offline-password-canary"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(dir, "adapter")
	if err := runCommand(t.Context(), []string{
		"init", "--dir", cfg, "--listen", containerListen, "--endpoint", "https://127.0.0.1:8443",
		"--account", "offline-reader", "--password-file", password,
	}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return cfg
}

type testImage struct{ id, platform string }

func localImage(t *testing.T, name string) testImage {
	t.Helper()
	meta := docker(t.Context(), t, nil, "image", "inspect", "--format", "{{.Id}} {{.Os}}/{{.Architecture}} {{.Config.User}}", "--", name)
	fields := strings.Fields(string(meta))
	if len(fields) != 3 || (fields[1] != "linux/amd64" && fields[1] != "linux/arm64") || fields[2] != "65532:65532" {
		t.Fatal("expected a Linux amd64 or arm64 image running as 65532:65532")
	}
	t.Logf("testing %s %s", fields[1], fields[0])
	return testImage{id: fields[0], platform: fields[1]}
}

func (image testImage) container(t *testing.T, options []string, command ...string) string {
	t.Helper()
	args := []string{"create", "--pull=never", "--platform", image.platform}
	args = append(args, options...)
	args = append(args, image.id)
	args = append(args, command...)
	id := strings.TrimSpace(string(docker(t.Context(), t, nil, args...)))
	t.Cleanup(func() {
		docker(context.WithoutCancel(t.Context()), t, nil, "rm", "--force", "--volumes", id)
	})
	return id
}

// Run the same signal test against the image executable. Stage the test
// process in a disposable volume, with only loopback for the simulated KSC.
func (image testImage) checkShutdown(t *testing.T) {
	t.Helper()
	proof := filepath.Join(t.TempDir(), "peer.test")
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "test", "-c", "-tags=live", "-o", proof, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+strings.TrimPrefix(image.platform, "linux/"))
	if err := build.Run(); err != nil {
		t.Fatalf("build Linux TLS peer: %v", err)
	}
	if err := os.Chmod(proof, 0o555); err != nil {
		t.Fatal(err)
	}
	id := image.container(t, []string{
		"--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--volume=/test", "--tmpfs=/tmp:rw,noexec,nosuid,nodev,size=16m,mode=1777",
		"--no-healthcheck", "--entrypoint=/test/peer.test", "--env=KSC_TEST_BINARY=/ksc-api-adapter",
	}, "-test.v", "-test.timeout=30s", "-test.run=^TestBinaryShutdownDuringSearch$")
	docker(ctx, t, nil, "cp", proof, id+":/test/peer.test")
	docker(ctx, t, nil, "start", id)
	code := docker(ctx, t, nil, "wait", id)
	logs := docker(ctx, t, nil, "logs", id)
	if strings.TrimSpace(string(code)) != "0" || !bytes.Contains(logs, []byte("--- PASS: TestBinaryShutdownDuringSearch")) {
		t.Fatalf("controlled image shutdown test failed (status %s)", bytes.TrimSpace(code))
	}
}

// A stopped container owns an anonymous volume. Docker cp -a can use
// that container's configured user, so match it to the tar header. The
// running container always uses the image's unprivileged user.
func (image testImage) createService(t *testing.T, mount imageMount, network string, command ...string) string {
	t.Helper()
	driver := docker(t.Context(), t, nil, "network", "inspect", "--format", "{{.Driver}}", "--", network)
	if strings.TrimSpace(string(driver)) != "bridge" {
		t.Fatal("the test requires a Docker bridge network")
	}
	stagingArgs := []string{"--network=none", "--volume=/adapter"}
	if mount.rootOwned {
		stagingArgs = append(stagingArgs, "--user=0:65532")
	}
	staging := image.container(t, stagingArgs)
	docker(t.Context(), t, mount.archive(t), "cp", "-a", "-", staging+":/adapter")
	return image.container(t, []string{
		"--network", network, "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--volumes-from", staging + ":ro", "--publish=127.0.0.1::8443", "--stop-timeout=30",
	}, command...)
}

type imageMount struct {
	dir       string
	rootOwned bool
}

func (mount imageMount) archive(t *testing.T) io.Reader {
	t.Helper()
	var buf bytes.Buffer
	archive := tar.NewWriter(&buf)
	entries, err := os.ReadDir(mount.dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			t.Fatal("expected a generated configuration directory containing regular files")
		}
		data, err := os.ReadFile(filepath.Join(mount.dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		header := &tar.Header{Name: entry.Name(), Size: int64(len(data)), Mode: int64(info.Mode().Perm()), Uid: 65532, Gid: 65532}
		if mount.rootOwned {
			header.Uid, header.Mode = 0, 0o440
		}
		if err := archive.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf
}

func startContainer(t *testing.T, id string, logs *bytes.Buffer) (string, func()) {
	t.Helper()
	docker(t.Context(), t, nil, "start", id)
	stopped := false
	stop := func() {
		t.Helper()
		if stopped {
			return
		}
		stopped = true
		ctx := context.WithoutCancel(t.Context())
		docker(ctx, t, nil, "stop", id)
		code := docker(ctx, t, nil, "inspect", "--format", "{{.State.ExitCode}}", id)
		if strings.TrimSpace(string(code)) != "0" {
			t.Fatalf("container exited with status %s", code)
		}
		if _, err := logs.Write(docker(ctx, t, nil, "logs", id)); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(stop)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for {
		state := docker(ctx, t, nil, "inspect", "--format", "{{.State.Running}} {{if .State.Health}}{{.State.Health.Status}}{{end}}", id)
		switch strings.TrimSpace(string(state)) {
		case "true healthy":
			address := strings.TrimSpace(string(docker(ctx, t, nil, "port", id, "8443/tcp")))
			if !strings.HasPrefix(address, "127.0.0.1:") {
				t.Fatal("expected a loopback-only publication")
			}
			return address, stop
		case "true starting":
		default:
			t.Fatalf("image failed to start or has no working health check (state %q)", state)
		}
		select {
		case <-ctx.Done():
			t.Fatal("timed out waiting for image readiness")
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func docker(ctx context.Context, t *testing.T, input io.Reader, args ...string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.Stdin = input
	// Keep Docker warnings out of binary tar streams and IDs. Only logs
	// need stderr because the adapter writes structured events there.
	var output bytes.Buffer
	cmd.Stdout = &output
	if args[0] == "logs" {
		cmd.Stderr = &output
	}
	err := cmd.Run()
	if err != nil {
		// Container output can contain private diagnostics. Never echo it.
		t.Fatalf("docker %s: %v", args[0], err)
	}
	return output.Bytes()
}
