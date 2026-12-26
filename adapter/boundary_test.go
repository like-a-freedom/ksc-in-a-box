package kscapiadapter

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type pkgRole int

const (
	roleOther pkgRole = iota
	roleCommand
	roleConfig
	roleRoot
	roleKSCAPI
	roleHTTPAPI
	roleKSCTest
	roleStdlibLeaf
)

// TestPackageImportBoundaries enforces the module import DAG, the test-only
// restriction on kscapitest, and zero external runtime dependencies in go.mod.
func TestPackageImportBoundaries(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	mod, requirements := readModule(t, filepath.Join(root, "go.mod"))
	if len(requirements) != 0 {
		t.Errorf("go.mod must contain zero external dependencies, got: %v", requirements)
	}

	err = walkModuleSources(root, func(path string) error {
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil {
			return rerr
		}
		fset := token.NewFileSet()
		file, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return perr
		}
		isTest := strings.HasSuffix(rel, "_test.go")
		role := classifyPackage(filepath.ToSlash(rel))
		if role == roleOther {
			t.Errorf("%s: package has no boundary rule", rel)
			return nil
		}
		for _, imp := range file.Imports {
			if msg := checkImportViolation(mod, role, isTest, imp); msg != "" {
				t.Errorf("%s: %s", rel, msg)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
}

func walkModuleSources(root string, visit func(string) error) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			// Returning SkipDir for a worktree's .git file skips every sibling.
			switch d.Name() {
			case ".git", ".superpowers", ".scratch":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		return visit(path)
	})
}

func TestBoundaryWalkIncludesWorktreeSources(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{".git", "orphan.go"} {
		if err := os.WriteFile(filepath.Join(root, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var files []string
	if err := walkModuleSources(root, func(path string) error {
		files = append(files, filepath.Base(path))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(files, []string{"orphan.go"}) {
		t.Fatalf("sources after worktree .git file = %v, want orphan.go", files)
	}
}

func TestBoundaryChecksRejectViolations(t *testing.T) {
	const mod = "github.com/like-a-freedom/ksc-in-a-box/adapter"
	imp := func(p string) *ast.ImportSpec {
		return &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(p)}}
	}
	cases := []struct {
		name    string
		role    pkgRole
		isTest  bool
		target  string
		wantErr bool
	}{
		{"command cannot bypass library", roleCommand, false, mod + "/internal/kscapi", true},
		{"command wires http", roleCommand, false, mod + "/internal/httpapi", false},
		{"config cannot import native transport", roleConfig, false, mod + "/internal/kscapi", true},
		{"config cannot import HTTP server", roleConfig, false, mod + "/internal/httpapi", true},
		{"config consumes public client limits", roleConfig, false, mod, false},
		{"library cannot depend on file config", roleRoot, false, mod + "/internal/config", true},
		{"config uses strict JSON", roleConfig, false, mod + "/internal/strictjson", false},
		{"leaf cannot import root", roleStdlibLeaf, false, mod, true},
		{"no unclassified package", roleOther, false, mod, true},
		{"unclassified stdlib only", roleOther, false, "strings", true},
		{"external dependency in optional build", roleRoot, false, "example.org/external", true},
		{"other module with shared prefix", roleRoot, false, mod + "-test", true},
		{"kscapi stdlib ok", roleKSCAPI, false, "net/http", false},
		{"kscapi cannot import root", roleKSCAPI, false, mod, true},
		{"kscapi cannot import httpapi", roleKSCAPI, false, mod + "/internal/httpapi", true},
		{"kscapi test can import kscapitest", roleKSCAPI, true, mod + "/internal/kscapitest", false},
		{"root can import kscapi", roleRoot, false, mod + "/internal/kscapi", false},
		{"root cannot import httpapi", roleRoot, false, mod + "/internal/httpapi", true},
		{"root cannot import cmd", roleRoot, false, mod + "/cmd/ksc-api-adapter", true},
		{"root non-test cannot import kscapitest", roleRoot, false, mod + "/internal/kscapitest", true},
		{"root test can import kscapitest", roleRoot, true, mod + "/internal/kscapitest", false},
		{"httpapi can import root", roleHTTPAPI, false, mod, false},
		{"httpapi cannot import kscapi", roleHTTPAPI, false, mod + "/internal/kscapi", true},
		{"httpapi cannot import cmd", roleHTTPAPI, false, mod + "/cmd/ksc-api-adapter", true},
		{"httpapi non-test cannot import kscapitest", roleHTTPAPI, false, mod + "/internal/kscapitest", true},
		{"httpapi test can import kscapitest", roleHTTPAPI, true, mod + "/internal/kscapitest", false},
		{"cmd non-test cannot import kscapitest", roleCommand, false, mod + "/internal/kscapitest", true},
		{"cmd test can import kscapitest", roleCommand, true, mod + "/internal/kscapitest", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := checkImportViolation(mod, tc.role, tc.isTest, imp(tc.target))
			if (msg != "") != tc.wantErr {
				t.Fatalf("checkImportViolation(%v, %v, %q) = %q, wantErr=%v", tc.role, tc.isTest, tc.target, msg, tc.wantErr)
			}
		})
	}

	for _, nested := range []string{"internal/kscapi/other/nested.go", "cmd/ksc-api-adapter/bypass/entry.go", "internal/endpoint/subpkg/another.go"} {
		if classifyPackage(nested) != roleOther {
			t.Errorf("unclassified directory inherited its parent's permissions: %s", nested)
		}
	}

	goMod := filepath.Join(t.TempDir(), "go.mod")
	content := "module\t\"example.com/test\"\n\ngo 1.27.5\n\nrequire\texample.com/a v1.0.0\n\nrequire (\n\texample.com/b v1.2.3\n\t// comment\n\texample.com/c v0.1.0 // indirect\n)\n"
	if err := os.WriteFile(goMod, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	want := []string{"example.com/a v1.0.0", "example.com/b v1.2.3", "example.com/c v0.1.0"}
	if module, got := readModule(t, goMod); module != "example.com/test" || !slices.Equal(got, want) {
		t.Fatalf("module %q, requirements %v, want example.com/test and %v", module, got, want)
	}
}

func classifyPackage(relSlash string) pkgRole {
	switch path.Dir(relSlash) {
	case ".":
		return roleRoot
	case "cmd/ksc-api-adapter":
		return roleCommand
	case "internal/config":
		return roleConfig
	case "internal/kscapitest":
		return roleKSCTest
	case "internal/kscapi":
		return roleKSCAPI
	case "internal/httpapi":
		return roleHTTPAPI
	case "internal/telemetry", "internal/endpoint", "internal/strictjson", "internal/secretfile", "internal/audit":
		return roleStdlibLeaf
	default:
		return roleOther
	}
}

func checkImportViolation(mod string, role pkgRole, isTest bool, imp *ast.ImportSpec) string {
	ip, err := strconv.Unquote(imp.Path.Value)
	if err != nil {
		return "invalid import path literal: " + imp.Path.Value
	}
	if role == roleOther {
		return "package has no boundary rule"
	}
	sub, local := strings.CutPrefix(ip, mod+"/")
	if ip == mod {
		sub = ""
	} else if !local {
		// Check imports on every build tag, even absent go.mod entries.
		first, _, _ := strings.Cut(ip, "/")
		if strings.Contains(first, ".") || first == "C" {
			return "external dependency: " + ip
		}
		return ""
	}
	if sub == "internal/kscapitest" {
		if isTest {
			return ""
		}
		return "non-test file must not import test harness: " + ip
	}
	if sub == "internal/telemetry" && (role == roleRoot || role == roleKSCAPI || role == roleHTTPAPI || role == roleCommand) {
		return ""
	}
	switch role {
	case roleCommand:
		switch sub {
		case "", "internal/httpapi", "internal/config", "internal/secretfile", "internal/audit":
			return ""
		}
		return "command cannot import " + ip
	case roleConfig:
		if sub == "" || sub == "internal/strictjson" || sub == "internal/endpoint" || sub == "internal/secretfile" {
			return ""
		}
		return "config cannot import " + ip
	case roleKSCTest:
		return "kscapitest must depend on stdlib only: " + ip
	case roleStdlibLeaf:
		return "internal leaf package must depend on stdlib only: " + ip
	case roleKSCAPI:
		if sub == "internal/endpoint" {
			return ""
		}
		return "internal/kscapi cannot import " + ip
	case roleRoot:
		if sub == "" {
			return ""
		}
		if sub == "internal/kscapi" {
			return ""
		}
		return "root package must not import " + ip
	case roleHTTPAPI:
		if sub == "" || sub == "internal/strictjson" {
			return ""
		}
		return "internal/httpapi must not import " + ip
	default:
		return "unclassified package imports " + ip
	}
}

// Use the toolchain's own module grammar, including quoted paths, grouped
// directives and tabs. JSON output is read-only and requires no downloads.
func readModule(t *testing.T, goMod string) (string, []string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "mod", "edit", "-json", goMod)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("read %s: %v", goMod, err)
	}
	var info struct {
		Module  struct{ Path string }
		Require []struct{ Path, Version string }
	}
	if err := json.Unmarshal(output, &info); err != nil || info.Module.Path == "" {
		t.Fatalf("invalid module metadata for %s: %v", goMod, err)
	}
	requirements := make([]string, len(info.Require))
	for i, req := range info.Require {
		requirements[i] = req.Path + " " + req.Version
	}
	return info.Module.Path, requirements
}
