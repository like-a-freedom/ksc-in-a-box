package kscapiadapter

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type coverageManifestFile struct {
	SchemaVersion             int                      `json:"schema_version"`
	KSCVersion                string                   `json:"ksc_version"`
	TotalMethods              int                      `json:"total_methods"`
	EffectiveExposedMethods   int                      `json:"effective_exposed_methods"`
	EffectiveInternalMethods  int                      `json:"effective_internal_methods"`
	EffectiveExcludedMethods  int                      `json:"effective_excluded_methods"`
	SummaryByDomain            map[string]int           `json:"summary_by_domain"`
	SummaryByTableDisposition map[string]int           `json:"summary_by_table_disposition"`
	SummaryByMappingStatus    map[string]int           `json:"summary_by_mapping_status"`
	Methods                   []coverageManifestMethod `json:"methods"`
}

type coverageManifestMethod struct {
	Class                string   `json:"class"`
	Method               string   `json:"method"`
	QualifiedName        string   `json:"qualified_name"`
	Section              string   `json:"section"`
	Disposition          string   `json:"disposition"`
	EffectiveDisposition string   `json:"effective_disposition"`
	Domain               *string  `json:"domain"`
	ExcludeReason        string   `json:"exclude_reason,omitempty"`
	MappingStatus        string   `json:"mapping_status"`
	DescriptorIDs        []string `json:"descriptor_ids,omitempty"`
	KSCAPIPresent        *bool    `json:"kscapi_present"`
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

func normalizeManifestNativeMethod(name string) string {
	parts := strings.Split(name, ".")
	if len(parts) == 3 && parts[1] == "ListTags" {
		switch parts[0] {
		case "HostsTags", "InventoryTags", "UmdmDeviceTags":
			return "ListTags." + parts[2]
		}
	}
	return name
}

func isIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func containsQualifiedMethod(text, qn string) bool {
	offset := 0
	for {
		idx := strings.Index(text[offset:], qn)
		if idx < 0 {
			return false
		}
		start := offset + idx
		end := start + len(qn)
		leftOK := start == 0 || !isIdentByte(text[start-1])
		rightOK := end == len(text) || !isIdentByte(text[end])
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
}

func TestCoverageManifestMappingStatusAndDescriptorParity(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("docs", "coverage-manifest.json"))
	if err != nil {
		t.Fatalf("read coverage-manifest.json: %v", err)
	}
	var m coverageManifestFile
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode coverage-manifest.json: %v", err)
	}
	if len(m.SummaryByMappingStatus) != 4 {
		t.Fatalf("summary_by_mapping_status = %v, want 4 keys (descriptor, internal_helper, gap, excluded)", m.SummaryByMappingStatus)
	}

	// Build expected map of normalized native method -> sorted unique Operation IDs.
	opSets := make(map[string]map[string]bool)
	for _, d := range AllDescriptors() {
		for _, nm := range d.NativeMethods {
			norm := normalizeManifestNativeMethod(nm)
			if opSets[norm] == nil {
				opSets[norm] = make(map[string]bool)
			}
			opSets[norm][string(d.ID)] = true
		}
	}
	expectedOps := make(map[string][]string, len(opSets))
	for nm, set := range opSets {
		ops := make([]string, 0, len(set))
		for op := range set {
			ops = append(ops, op)
		}
		slices.Sort(ops)
		expectedOps[nm] = ops
	}

	// Read all non-test Go sources under internal/kscapi/.
	matches, err := filepath.Glob(filepath.Join("internal", "kscapi", "*.go"))
	if err != nil {
		t.Fatalf("glob internal/kscapi/*.go: %v", err)
	}
	var buf strings.Builder
	for _, p := range matches {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		data, rerr := os.ReadFile(p)
		if rerr != nil {
			t.Fatalf("read %s: %v", p, rerr)
		}
		buf.Write(data)
		buf.WriteByte('\n')
	}
	kscapiText := buf.String()

	manifestByQN := make(map[string]coverageManifestMethod, len(m.Methods))
	counts := map[string]int{
		"descriptor":      0,
		"internal_helper": 0,
		"gap":             0,
		"excluded":        0,
	}
	for _, entry := range m.Methods {
		manifestByQN[entry.QualifiedName] = entry
		switch entry.MappingStatus {
		case "descriptor", "internal_helper", "gap", "excluded":
			counts[entry.MappingStatus]++
		default:
			t.Fatalf("invalid mapping_status %q for %s", entry.MappingStatus, entry.QualifiedName)
		}
		if entry.EffectiveDisposition == "exclude" && entry.MappingStatus != "excluded" {
			t.Errorf("%s has effective_disposition=exclude but mapping_status=%q", entry.QualifiedName, entry.MappingStatus)
		}
		if entry.EffectiveDisposition != "exclude" && entry.MappingStatus == "excluded" {
			t.Errorf("%s has effective_disposition=%q but mapping_status=excluded", entry.QualifiedName, entry.EffectiveDisposition)
		}

		wantOps := expectedOps[entry.QualifiedName]
		if len(wantOps) > 0 {
			if entry.MappingStatus != "descriptor" {
				t.Errorf("%s is referenced by descriptors %v but mapping_status=%q", entry.QualifiedName, wantOps, entry.MappingStatus)
			}
			gotOps := slices.Clone(entry.DescriptorIDs)
			slices.Sort(gotOps)
			if !slices.Equal(gotOps, wantOps) {
				t.Errorf("%s descriptor_ids = %v, want %v", entry.QualifiedName, entry.DescriptorIDs, wantOps)
			}
		} else {
			if entry.MappingStatus == "descriptor" {
				t.Errorf("%s has mapping_status=descriptor but no descriptor references it", entry.QualifiedName)
			}
			if len(entry.DescriptorIDs) != 0 {
				t.Errorf("%s has unexpected descriptor_ids=%v", entry.QualifiedName, entry.DescriptorIDs)
			}
		}

		if entry.KSCAPIPresent == nil {
			t.Fatalf("%s missing kscapi_present boolean", entry.QualifiedName)
		}
		if got, want := *entry.KSCAPIPresent, containsQualifiedMethod(kscapiText, entry.QualifiedName); got != want {
			t.Errorf("%s kscapi_present = %v, want %v", entry.QualifiedName, got, want)
		}
	}

	var totalCount int
	for status, want := range counts {
		totalCount += want
		if got, ok := m.SummaryByMappingStatus[status]; !ok || got != want {
			t.Errorf("summary_by_mapping_status[%q] = %d (present=%v), want %d", status, got, ok, want)
		}
	}
	if totalCount != m.TotalMethods {
		t.Fatalf("sum(mapping_status) = %d, want total_methods=%d", totalCount, m.TotalMethods)
	}

	for nm, ops := range expectedOps {
		if _, ok := manifestByQN[nm]; !ok {
			t.Errorf("descriptor NativeMethod %q (ops=%v) missing from coverage-manifest.json", nm, ops)
		}
	}
}
