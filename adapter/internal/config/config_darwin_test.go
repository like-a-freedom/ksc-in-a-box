package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLoadRejectsWritableDirectoryACL(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"listen":"127.0.0.1:8443","tls_cert_file":"cert.pem"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.CommandContext(t.Context(), "/bin/chmod", "+a", "everyone allow add_file,delete_child", dir).CombinedOutput(); err != nil {
		t.Fatalf("install directory ACL: %v %s", err, msg)
	}
	if _, _, err := LoadProbe(t.Context(), path); err == nil {
		t.Fatal("accepted a configuration in a directory with a replacement grant")
	}
}
