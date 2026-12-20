package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInitRejectsInheritedReadGrants(t *testing.T) {
	parent := t.TempDir()
	password := filepath.Join(parent, "password")
	if err := os.WriteFile(password, []byte("test input"), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.CommandContext(t.Context(), "/bin/chmod", "+a", "everyone allow read,file_inherit,directory_inherit", parent).CombinedOutput(); err != nil {
		t.Fatalf("install inheritable ACL: %v %s", err, msg)
	}
	dir := filepath.Join(parent, "new")
	if err := runCommand(t.Context(), []string{"init", "--dir", dir, "--endpoint", "https://ksc.example.invalid:13299", "--account", "reader", "--password-file", password}, io.Discard); err == nil {
		t.Fatal("init wrote secrets with an inherited grant")
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("incomplete directory remained: %v", err)
	}
}
