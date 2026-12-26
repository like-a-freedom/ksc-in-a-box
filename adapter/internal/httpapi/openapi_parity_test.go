package httpapi

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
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
