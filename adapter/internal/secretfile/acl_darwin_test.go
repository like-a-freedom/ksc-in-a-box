package secretfile

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDarwinFileACL(t *testing.T) {
	for _, tc := range []struct {
		name, rule         string
		secretOK, publicOK bool
	}{
		{name: "plain", secretOK: true, publicOK: true},
		{name: "deny only", rule: "everyone deny execute", secretOK: true, publicOK: true},
		{name: "read", rule: "everyone allow read", publicOK: true},
		{name: "write", rule: "everyone allow write"},
		{name: "change permissions", rule: "everyone allow writesecurity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(path, []byte("test input"), 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.rule != "" {
				if msg, err := exec.CommandContext(t.Context(), "/bin/chmod", "+a", tc.rule, path).CombinedOutput(); err != nil {
					t.Fatalf("install file ACL: %v %s", err, msg)
				}
			}
			if _, err := ReadFile(t.Context(), path, RuntimePolicy()); (err == nil) != tc.secretOK {
				t.Errorf("secret accepted=%t want=%t err=%v", err == nil, tc.secretOK, err)
			}
			if _, err := ReadTrusted(t.Context(), path); (err == nil) != tc.publicOK {
				t.Errorf("trusted input accepted=%t want=%t err=%v", err == nil, tc.publicOK, err)
			}
		})
	}
}

func TestDarwinACLRejectsMalformedBounds(t *testing.T) {
	for _, raw := range [][]byte{nil, make([]byte, 11), make([]byte, 12), {12, 0, 0, 0, 255, 255, 255, 255, 44, 0, 0, 0}, {12, 0, 0, 0, 8, 0, 0, 0, 255, 255, 255, 255}} {
		if err := validateDarwinACL(raw, true); err == nil {
			t.Errorf("accepted malformed ACL %x", raw)
		}
	}
}
