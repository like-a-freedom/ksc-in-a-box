package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestBusinessRoutesMatchOpenAPIOperationIDs(t *testing.T) {
	specPath := filepath.Join("..", "..", "docs", "openapi.yaml")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read openapi.yaml: %v", err)
	}
	re := regexp.MustCompile(`(?m)^\s+operationId:\s*([A-Za-z0-9_]+)\s*$`)
	matches := re.FindAllStringSubmatch(string(raw), -1)
	specIDs := make([]string, 0, len(matches))
	for _, m := range matches {
		specIDs = append(specIDs, m[1])
	}
	slices.Sort(specIDs)

	routes := businessRoutes()
	routeIDs := make([]string, 0, len(routes))
	for _, r := range routes {
		routeIDs = append(routeIDs, r.operationID)
	}
	slices.Sort(routeIDs)

	if !slices.Equal(routeIDs, specIDs) {
		t.Fatalf("businessRoutes operationIds != openapi.yaml operationIds\nroutes: %v\nspec:   %v", routeIDs, specIDs)
	}
}

// TestPreviewRoutesHaveNoDescriptor pins the preview model: all 49
// preview routes are descriptor-less dry-run projections of their mutating
// sibling (descriptor resolved from the sibling's operationID at handler
// time), and every non-preview business route must resolve to a descriptor.
func TestPreviewRoutesHaveNoDescriptor(t *testing.T) {
	for _, r := range businessRoutes() {
		_, hasDesc := adapter.LookupDescriptorByOpenAPIID(r.operationID)
		if strings.HasPrefix(r.operationID, "preview") {
			if hasDesc {
				t.Errorf("preview route %s unexpectedly has a descriptor", r.operationID)
			}
			continue
		}
		if r.operationID == "probe" || r.operationID == "unmatched" {
			continue
		}
		if !hasDesc {
			t.Errorf("route %s (%s) has no descriptor", r.method+" "+r.path, r.operationID)
		}
	}
}

// TestGetRoutesHaveReadImpact guards the read-only service mode contract:
// every GET business route must resolve to a descriptor with ImpactRead,
// otherwise a read-only CapabilityPolicy would wrongly reject a safe read
// with 403. Preview routes (no descriptor) are exempt.
func TestGetRoutesHaveReadImpact(t *testing.T) {
	for _, r := range businessRoutes() {
		if r.method != http.MethodGet {
			continue
		}
		desc, ok := adapter.LookupDescriptorByOpenAPIID(r.operationID)
		if !ok {
			continue
		}
		if desc.Impact != adapter.ImpactRead {
			t.Errorf("GET %s (%s) has impact %s, want read", r.path, r.operationID, desc.Impact)
		}
	}
}
