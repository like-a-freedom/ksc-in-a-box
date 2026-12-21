//go:build live

package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLiveKSCMilestone1(t *testing.T) {
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1 to run the opt-in KSC 17 smoke test")
	}
	endpoint := requiredLiveEnv(t, "KSC_LIVE_ENDPOINT")
	account := requiredLiveEnv(t, "KSC_LIVE_ACCOUNT")
	passwordPath := requiredLiveEnv(t, "KSC_LIVE_PASSWORD_FILE")
	caPath := requiredLiveEnv(t, "KSC_LIVE_CA_FILE")
	adapterDir := filepath.Join(t.TempDir(), "adapter")
	var image testImage
	var listen, network string
	if name := os.Getenv("KSC_TEST_IMAGE"); name != "" {
		network = requiredLiveEnv(t, "KSC_LIVE_NETWORK")
		image = localImage(t, name)
		listen = containerListen
	} else {
		if os.Getenv("KSC_LIVE_NETWORK") != "" {
			t.Fatal("KSC_LIVE_NETWORK requires KSC_TEST_IMAGE")
		}
		listen = freeTCPAddress(t)
	}
	if err := runCommand(t.Context(), []string{"init", "--dir", adapterDir, "--listen", listen, "--endpoint", endpoint, "--account", account, "--password-file", passwordPath, "--ca-file", caPath}, io.Discard); err != nil {
		t.Fatalf("initialize live smoke-test adapter: %v", err)
	}
	client := liveHTTPClient(t, adapterDir)
	token := string(liveFile(t, adapterDir, "operator.token"))
	// Inspect only the normalized private copies that init already validated.
	secrets := [][]byte{
		liveFile(t, adapterDir, "ksc-password"), liveFile(t, adapterDir, "reference.key"),
		[]byte(token), []byte(account),
	}
	checkRedaction := func(body []byte) {
		t.Helper()
		for _, secret := range secrets {
			if len(secret) > 0 && bytes.Contains(body, secret) {
				t.Fatal("configured credential found in live response or logs")
			}
		}
	}
	var savedDevice string
	extraSearches := 0
	search := func(role, ref string, limit int) {
		t.Helper()
		body := liveSearch(t, client, listen, token, ref, limit)
		checkRedaction(body)
		page := checkLivePage(t, body, limit)
		for _, row := range page.Items {
			var device struct {
				Ref         string     `json:"ref"`
				Origin      string     `json:"origin"`
				Unresolved  string     `json:"unresolved"`
				DisplayName *string    `json:"display_name"`
				LastSeen    *time.Time `json:"last_seen"`
				Status      *struct{ State string }
				FQDN        *string
				Issues      []struct {
					Field string `json:"field"`
				} `json:"issues"`
			}
			if err := json.Unmarshal(row, &device); err != nil || device.Origin != "standalone" {
				t.Fatal("unexpected live device shape")
			}
			if device.Ref != "" {
				if limit == 100 && savedDevice == "" {
					savedDevice = device.Ref
				}
				if _, err := adapter.ParseDeviceRef(device.Ref); err != nil || device.Unresolved != "" {
					t.Fatal("invalid live device reference")
				}
			} else if device.Unresolved != "identity_unresolved" {
				t.Fatal("missing device identity evidence")
			}
			for field, missing := range map[string]bool{"display_name": device.DisplayName == nil, "fqdn": device.FQDN == nil, "status": device.Status == nil, "last_seen": device.LastSeen == nil} {
				issue := false
				for _, v := range device.Issues {
					if v.Field == field {
						issue = true
					}
				}
				if missing != issue {
					t.Fatalf("inconsistent presence for %s", field)
				}
			}
			if device.Status != nil {
				t.Logf("state=%s last_seen present=%t", device.Status.State, device.LastSeen != nil)
			}
		}
		if limit == 100 && len(page.Items) > 0 {
			extraSearches = checkLiveFilter(t, client, listen, token, ref, limit, page, checkRedaction)
		}
		t.Logf("role=%s limit=%d returned=%d coverage=%s has_more=%t", role, limit, *page.Returned, page.Coverage, *page.HasMore)
	}
	var savedRef string
	for restart := range 2 {
		var serviceLogs bytes.Buffer
		previous := token
		if restart > 0 {
			next, err := randomSecretText()
			if err != nil {
				t.Fatal(err)
			}
			token = next
			secrets = append(secrets, []byte(next))
			if err := os.WriteFile(filepath.Join(adapterDir, "operator.token"), []byte(next), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var stop func()
		if image.id == "" {
			stop = startTestService(t, filepath.Join(adapterDir, "config.json"), &serviceLogs, 25*time.Second)
		} else {
			id := image.createService(t, imageMount{dir: adapterDir}, network, "serve", "--debug")
			listen, stop = startContainer(t, id, &serviceLogs)
		}
		if restart > 0 {
			// The first authenticated operation on a fresh instance uses the
			// saved reference. A rejected token must never reach KSC.
			checkRedaction(liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/groups/roots", previous, nil, http.StatusUnauthorized))
			if savedDevice != "" {
				body := liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/devices/"+savedDevice, token, nil, http.StatusOK)
				checkRedaction(body)
				var result struct{ Ref string }
				if err := json.Unmarshal(body, &result); err != nil || result.Ref != savedDevice {
					t.Fatal("device reference changed across restart")
				}
				t.Log("verified saved device after restart and token rotation")
			}
			search("unassigned after restart", savedRef, 1)
		}
		start := time.Now()
		rootsBody := liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/groups/roots", token, nil, http.StatusOK)
		if restart == 0 {
			t.Logf("first authenticated roots request: %s", time.Since(start).Round(time.Millisecond))
		}
		checkRedaction(rootsBody)
		fieldBody := liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/devices/fields?name=display_name&use=select", token, nil, http.StatusOK)
		checkRedaction(fieldBody)
		definitions := checkLivePage(t, fieldBody, 1)
		var field struct {
			ID string `json:"id"`
		}
		if len(definitions.Items) != 1 || json.Unmarshal(definitions.Items[0], &field) != nil || field.ID != "display_name" {
			t.Fatal("missing selectable display_name")
		}
		managed, unassigned := liveRoots(t, rootsBody)
		if restart == 0 {
			savedRef = unassigned
			search("managed", managed, 1)
			search("unassigned", unassigned, 1)
			search("unassigned", unassigned, 100)
		} else if unassigned != savedRef {
			t.Fatal("group reference changed across adapter restart")
		}

		stop()
		checkRedaction(serviceLogs.Bytes())
		if savedDevice != "" && bytes.Contains(serviceLogs.Bytes(), []byte(savedDevice)) {
			t.Fatal("device reference leaked to logs")
		}
		checkLiveRPCs(t, serviceLogs.Bytes(), restart > 0, extraSearches)
	}
}

func checkLiveFilter(t *testing.T, client *http.Client, listen, token, ref string, limit int, page livePage, checkRedaction func([]byte)) int {
	t.Helper()
	var source struct {
		Name string `json:"display_name"`
		Ref  string `json:"ref"`
	}
	if err := json.Unmarshal(page.Items[0], &source); err != nil {
		t.Fatal(err)
	}
	if source.Name == "" || source.Ref == "" || strings.ContainsAny(source.Name, "*?[]") {
		t.Log("no usable name and reference for literal search")
		return 0
	}
	detail := liveRequest(t, client, http.MethodGet, "https://"+listen+"/v1/devices/"+source.Ref, token, nil, http.StatusOK)
	checkRedaction(detail)
	var got struct {
		Ref  string
		Name string `json:"display_name"`
	}
	if err := json.Unmarshal(detail, &got); err != nil || got.Ref != source.Ref || got.Name != source.Name {
		t.Fatal("direct device lookup mismatch")
	}
	var first [2]string
	for i, order := range []string{"asc", "desc"} {
		req, err := json.Marshal(map[string]any{"group": ref, "sort": []adapter.DeviceSort{{Field: adapter.DisplayName, Order: order}}, "limit": 1})
		if err != nil {
			t.Fatal(err)
		}
		body := liveRequest(t, client, http.MethodPost, "https://"+listen+"/v1/devices/search", token, req, http.StatusOK)
		checkRedaction(body)
		sorted := checkLivePage(t, body, 1)
		var top struct {
			Name string `json:"display_name"`
		}
		if len(sorted.Items) != 1 || json.Unmarshal(sorted.Items[0], &top) != nil {
			t.Fatal("empty sorted page")
		}
		first[i] = top.Name
	}
	if len(page.Items) == 2 && page.Coverage == "complete" {
		var second struct {
			Name string `json:"display_name"`
		}
		if err := json.Unmarshal(page.Items[1], &second); err != nil {
			t.Fatal(err)
		}
		if (source.Name == "ksc-test-1" && second.Name == "ksc-test-2" || source.Name == "ksc-test-2" && second.Name == "ksc-test-1") && first != [2]string{"ksc-test-1", "ksc-test-2"} {
			t.Fatal("sort did not reverse distinct lab names")
		}
	}
	t.Log("verified direct lookup and ascending/descending searches")
	for _, name := range []string{source.Name, `ksc-api-adapter-"missing"-165b8aaf`} {
		request, err := json.Marshal(map[string]any{"group": ref, "fields": []string{"fqdn"}, "filter": adapter.DeviceFilter{Field: adapter.DisplayName, Op: "eq", Value: name}, "limit": limit})
		if err != nil {
			t.Fatal(err)
		}
		raw := liveRequest(t, client, http.MethodPost, "https://"+listen+"/v1/devices/search", token, request, http.StatusOK)
		checkRedaction(raw)
		filtered := checkLivePage(t, raw, limit)

		found := false
		for _, item := range filtered.Items {
			var result struct {
				Ref    string  `json:"ref"`
				Name   *string `json:"display_name"`
				FQDN   *string `json:"fqdn"`
				Issues []struct{ Field string }
			}
			if err := json.Unmarshal(item, &result); err != nil || result.Name != nil || result.FQDN == nil && (len(result.Issues) != 1 || result.Issues[0].Field != "fqdn") {
				t.Fatal("invalid FQDN projection")
			}
			if result.Ref == source.Ref {
				found = true
				t.Logf("matched reference, FQDN present=%t", result.FQDN != nil)
			}
		}
		if name == source.Name && !found || name != source.Name && len(filtered.Items) != 0 {
			t.Fatal("unexpected filtered result")
		}
	}

	return 4
}

func liveRoots(t *testing.T, rootsBody []byte) (managed, unassigned string) {
	t.Helper()
	var refs [2]string
	roots := checkLivePage(t, rootsBody, 2)
	if len(roots.Items) != 2 || roots.Coverage != "complete" {
		t.Fatal("expected both live roots")
	}
	for i, role := range []string{"managed", "unassigned"} {
		var item struct {
			Ref    string `json:"ref"`
			Role   string `json:"role"`
			Origin string `json:"origin"`
		}
		if err := json.Unmarshal(roots.Items[i], &item); err != nil || item.Role != role || item.Origin != "standalone" {
			t.Fatal("unexpected live root shape or order")
		}
		if _, err := adapter.ParseGroupRef(item.Ref); err != nil {
			t.Fatal("invalid live group reference")
		}
		refs[i] = item.Ref
	}
	return refs[0], refs[1]
}

func liveSearch(t *testing.T, client *http.Client, listen, token, ref string, limit int) []byte {
	t.Helper()
	request, err := json.Marshal(map[string]any{"group": ref, "limit": limit})
	if err != nil {
		t.Fatalf("encode live request: %v", err)
	}
	return liveRequest(t, client, http.MethodPost, "https://"+listen+"/v1/devices/search", token, request, http.StatusOK)
}

func checkLiveRPCs(t *testing.T, logs []byte, rotated bool, extra int) {
	t.Helper()
	var starts, ends, searches, releases, probes, rejected int
	var pending string
	for line := range bytes.Lines(logs) {
		var record struct {
			Event    string `json:"msg"`
			Status   int    `json:"status"`
			Route    string `json:"route"`
			RPCs     *int   `json:"rpc_count"`
			ID       string `json:"request_id"`
			Method   string `json:"method"`
			Outcome  string `json:"outcome"`
			Cleanup  string `json:"cleanup"`
			Acquired *bool  `json:"accessor_acquired"`
		}
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatal("live logs are not JSON")
		}
		if record.Cleanup == "unconfirmed" {
			t.Fatal("unconfirmed cleanup during live test")
		}
		if record.Event == "http_request_completed" {
			if record.ID == pending && pending != "" {
				t.Fatal("business request completed before releasing its accessor")
			}
			if record.Status == http.StatusUnauthorized || record.Route == "/readyz" || record.Route == "/v1/devices/fields" {
				if record.RPCs == nil || *record.RPCs != 0 {
					t.Fatal("probe or rejected request did not report zero KSC calls")
				}
				switch record.Status {
				case http.StatusUnauthorized:
					rejected++
				case http.StatusOK:
					if record.Route == "/readyz" {
						probes++
					}
				}
			}
		}
		if record.Event != "ksc_rpc" {
			continue
		}
		if record.Outcome != "success" || record.ID == "" {
			t.Fatalf("KSC method %s failed or had no request ID", record.Method)
		}
		if pending != "" && pending != record.ID {
			t.Fatal("another request started before the accessor was released")
		}
		switch record.Method {
		case "Session.StartSession":
			starts++
		case "Session.EndSession":
			ends++
		case "HostGroup.FindHosts":
			searches++
			if record.Acquired == nil || pending != "" {
				t.Fatal("missing or ambiguous KSC accessor ownership evidence")
			}
			if *record.Acquired {
				pending = record.ID
			}
		case "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release":
			if pending != record.ID {
				t.Fatal("accessor used outside the acquiring search")
			}
			if record.Method == "ChunkAccessor.Release" {
				releases++
				pending = ""
			}
		}
	}
	wantSearches, wantRejected := 3+extra, 0
	if rotated {
		wantSearches, wantRejected = 1, 1
	}
	if rejected != wantRejected || probes == 0 {
		t.Fatalf("expected %d rejections and readiness, got %d rejections and %d probes", wantRejected, rejected, probes)
	}
	if starts != 1 || ends != 1 || searches != wantSearches || pending != "" {
		t.Fatalf("unexpected lifecycle: starts=%d ends=%d searches=%d releases=%d pending=%t", starts, ends, searches, releases, pending != "")
	}
	t.Logf("sessions started=%d ended=%d searches=%d accessors released=%d", starts, ends, searches, releases)
}

type livePage struct {
	Items    []json.RawMessage `json:"items"`
	Returned *int              `json:"returned"`
	Coverage string            `json:"coverage"`
	HasMore  *bool             `json:"has_more"`
	Error    json.RawMessage   `json:"error"`
	Warnings json.RawMessage   `json:"warnings"`
}

func checkLivePage(t *testing.T, body []byte, limit int) livePage {
	t.Helper()
	var page livePage
	if err := json.Unmarshal(body, &page); err != nil || page.Items == nil || page.Returned == nil || *page.Returned != len(page.Items) || len(page.Items) > limit || page.HasMore == nil || page.Error != nil || page.Warnings != nil {
		t.Fatal("live page was malformed, incomplete or contained warnings")
	}
	if (page.Coverage != "complete" || *page.HasMore) && (page.Coverage != "truncated" || !*page.HasMore || *page.Returned != limit) {
		t.Fatal("live page has inconsistent coverage")
	}
	return page
}

func requiredLiveEnv(t *testing.T, name string) string {
	t.Helper()
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		t.Fatalf("KSC_LIVE_TEST=1 requires %s", name)
	}
	return value
}

func liveFile(t *testing.T, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil || len(data) == 0 {
		t.Fatalf("read generated %s: missing or empty file", name)
	}
	return data
}

func liveHTTPClient(t *testing.T, dir string) *http.Client {
	t.Helper()
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(liveFile(t, dir, "tls.crt")) {
		t.Fatal("generated certificate could not be added to test trust")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func liveRequest(t *testing.T, client *http.Client, method, target, token string, body []byte, wantStatus int) []byte {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, target, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create live %s request (%T)", method, err)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if method == http.MethodPost {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("live %s transport failure (%T)", method, err)
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			t.Errorf("close live HTTP response body: %v", err)
		}
	}()
	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read live HTTP response: %v", err)
	}
	if response.StatusCode != wantStatus {
		t.Fatalf("live %s returned HTTP %d, want %d", method, response.StatusCode, wantStatus)
	}
	wantType := "application/json"
	if wantStatus >= 400 {
		wantType = "application/problem+json"
		var problem struct {
			Status    int    `json:"status"`
			RequestID string `json:"request_id"`
		}
		if err := json.Unmarshal(responseBody, &problem); err != nil || problem.Status != wantStatus || problem.RequestID != response.Header.Get("X-Request-ID") {
			t.Fatal("invalid HTTP problem")
		}
	}
	if response.Header.Get("Cache-Control") != "no-store" || response.Header.Get("X-Request-ID") == "" || response.Header.Get("Content-Type") != wantType {
		t.Fatal("live response omitted required headers")
	}
	return responseBody
}
