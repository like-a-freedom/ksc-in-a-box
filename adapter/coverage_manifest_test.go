package kscapiadapter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type coverageManifestFile struct {
	SchemaVersion             int                      `json:"schema_version"`
	KSCVersion                string                   `json:"ksc_version"`
	TotalMethods              int                      `json:"total_methods"`
	EffectiveExposedMethods   int                      `json:"effective_exposed_methods"`
	EffectiveInternalMethods  int                      `json:"effective_internal_methods"`
	EffectiveExcludedMethods  int                      `json:"effective_excluded_methods"`
	SummaryByPhase            map[string]int           `json:"summary_by_phase"`
	SummaryByTableDisposition map[string]int           `json:"summary_by_table_disposition"`
	Methods                   []coverageManifestMethod `json:"methods"`
}

type coverageManifestMethod struct {
	Class                string  `json:"class"`
	Method               string  `json:"method"`
	QualifiedName        string  `json:"qualified_name"`
	Section              string  `json:"section"`
	Disposition          string  `json:"disposition"`
	EffectiveDisposition string  `json:"effective_disposition"`
	Phase                *string `json:"phase"`
	ExcludeReason        string  `json:"exclude_reason,omitempty"`
}

func TestCoverageManifestCompleteness(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("docs", "coverage-manifest.json"))
	if err != nil {
		t.Fatalf("read coverage-manifest.json: %v", err)
	}
	var m coverageManifestFile
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode coverage-manifest.json: %v", err)
	}
	if m.SchemaVersion != 1 {
		t.Fatalf("schema_version = %d, want 1", m.SchemaVersion)
	}
	if m.TotalMethods != 899 || len(m.Methods) != 899 {
		t.Fatalf("total_methods=%d len(methods)=%d, want 899", m.TotalMethods, len(m.Methods))
	}
	if m.EffectiveExposedMethods != 701 || m.EffectiveInternalMethods != 69 || m.EffectiveExcludedMethods != 129 {
		t.Fatalf("effective counts = (%d, %d, %d), want (701, 69, 129)",
			m.EffectiveExposedMethods, m.EffectiveInternalMethods, m.EffectiveExcludedMethods)
	}
	seen := make(map[string]bool, len(m.Methods))
	var exposed, internal, excluded int
	for _, entry := range m.Methods {
		if entry.Class == "" || entry.Method == "" || entry.QualifiedName == "" {
			t.Fatalf("incomplete entry: %+v", entry)
		}
		if seen[entry.QualifiedName] {
			t.Fatalf("duplicate qualified_name: %s", entry.QualifiedName)
		}
		seen[entry.QualifiedName] = true
		switch entry.EffectiveDisposition {
		case "expose":
			exposed++
		case "internal":
			internal++
		case "exclude":
			excluded++
		default:
			t.Fatalf("invalid effective_disposition %q for %s", entry.EffectiveDisposition, entry.QualifiedName)
		}
	}
	if exposed != m.EffectiveExposedMethods || internal != m.EffectiveInternalMethods || excluded != m.EffectiveExcludedMethods {
		t.Fatalf("counted effective = (%d,%d,%d), manifest says (%d,%d,%d)",
			exposed, internal, excluded,
			m.EffectiveExposedMethods, m.EffectiveInternalMethods, m.EffectiveExcludedMethods)
	}
	for _, excludedName := range []string{
		"UserDevicesApi.GetMultitenancyServersInfo",
		"UserDevicesApi.GetMultitenancyServerSettings",
		"UserDevicesApi.SetMultitenancyServerSettings",
	} {
		if !seen[excludedName] {
			t.Fatalf("missing %s from manifest", excludedName)
		}
	}
}
