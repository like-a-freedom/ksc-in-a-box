package kscapi

import (
	"encoding/json/v2"
	"fmt"
	"strings"
	"testing"
)

func TestW7ServerMethodPoliciesCompleteness(t *testing.T) {
	policies := w7ServerMethodPolicies()
	if got := len(policies); got != 205 {
		t.Fatalf("len(w7ServerMethodPolicies()) = %d, want 205", got)
	}
	for method, want := range policies {
		got, ok := lookupMethodPolicy(method)
		if !ok {
			t.Errorf("method %s missing from registry", method)
			continue
		}
		if got != want {
			t.Errorf("registry policy mismatch for %s: got %+v, want %+v", method, got, want)
		}
	}
	for _, excluded := range []string{
		"/api/v1.0/UserDevicesApi.GetMultitenancyServersInfo",
		"/api/v1.0/UserDevicesApi.GetMultitenancyServerSettings",
		"/api/v1.0/UserDevicesApi.SetMultitenancyServerSettings",
	} {
		if _, ok := policies[excluded]; ok {
			t.Errorf("excluded multitenancy method %s must not be in W7 policy map", excluded)
		}
		if _, ok := lookupMethodPolicy(excluded); ok {
			t.Errorf("excluded multitenancy method %s must not be in registry", excluded)
		}
	}
}

func TestW7SecretRedaction(t *testing.T) {
	secret := "super-secret-value-xyz"
	sb := NewW7SecretBytes([]byte(secret))
	ss := NewW7SecretString(secret)

	for _, s := range []string{
		sb.String(), sb.GoString(), fmt.Sprintf("%v", sb), fmt.Sprintf("%#v", sb),
		ss.String(), ss.GoString(), fmt.Sprintf("%v", ss), fmt.Sprintf("%#v", ss),
	} {
		if strings.Contains(s, secret) {
			t.Errorf("secret leaked in formatted output: %s", s)
		}
	}
	b, err := json.Marshal(struct {
		B W7SecretBytes  `json:"b"`
		S W7SecretString `json:"s"`
	}{B: sb, S: ss})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), secret) {
		t.Errorf("secret leaked in JSON: %s", string(b))
	}

	entra := W7EntraIdSettings{TenantID: "t1", ClientID: "c1", ClientSecret: sb}
	if strings.Contains(entra.String(), secret) || strings.Contains(entra.GoString(), secret) {
		t.Errorf("EntraId secret leaked: %s", entra.String())
	}
	gcm := W7GcmServerSettings{Configured: true, SenderID: "123", APIKey: ss}
	if strings.Contains(gcm.String(), secret) || strings.Contains(gcm.GoString(), secret) {
		t.Errorf("GCM API key leaked: %s", gcm.String())
	}
	ns := W7SsoNonceState{Nonce: ss, State: ss}
	if strings.Contains(ns.String(), secret) || strings.Contains(ns.GoString(), secret) {
		t.Errorf("SSO nonce/state leaked: %s", ns.String())
	}
}

func TestW7BuildersAndValidation(t *testing.T) {
	if _, err := W7BuildAdmServerChangeSharedFolder(""); err == nil {
		t.Error("expected error for empty shared folder")
	}
	if _, err := W7BuildCertPoolGetCertificateInfo(0, 0); err == nil {
		t.Error("expected error for invalid cert function")
	}
	if _, err := W7BuildDatabaseCheckBackupPath(""); err == nil {
		t.Error("expected error for empty backup path")
	}
	if req := W7BuildSsoGetSettings(true); req["bExtenedSettings"] != true {
		t.Errorf("expected vendor typo bExtenedSettings=true, got %#v", req)
	}
	if _, err := W7BuildGcmUpdateServerSettings("", NewW7SecretString("k")); err == nil {
		t.Error("expected error for empty GCM sender ID")
	}
	if _, err := W7BuildFileCatByID(0); err == nil {
		t.Error("expected error for zero category ID")
	}
	if _, err := W7BuildUserDevGetDevice(0); err == nil {
		t.Error("expected error for zero device ID")
	}
	if req := W7BuildOAuth2FilterByState(2); req["nFilterByState"] != 2 {
		t.Errorf("unexpected OAuth2 filter req: %#v", req)
	}
}

func TestW7Decoders(t *testing.T) {
	if _, err := W7DecodeMigrationProducts(Envelope{PxgRetVal: []byte(`[{"type":"params","value":{"strProductName":"1093","strProductVersion":"1.0.0.0"}}]`)}); err != nil {
		t.Errorf("W7DecodeMigrationProducts unexpected err: %v", err)
	}
	info, err := W7DecodeModulesIntegrityInfo(Envelope{PxgRetVal: []byte(`{"type":"params","value":{"IsInvoked":false}}`)})
	if err != nil {
		t.Fatalf("W7DecodeModulesIntegrityInfo err: %v", err)
	}
	if info.IsInvoked {
		t.Errorf("expected IsInvoked=false")
	}
	gcm, err := W7DecodeGcmServerSettingsRaw([]byte(`{"PxgRetVal":true,"wstrSenderId":"s1","wstrApiKey":"secret-k"}`))
	if err != nil {
		t.Fatalf("W7DecodeGcmServerSettingsRaw err: %v", err)
	}
	if !gcm.Configured || gcm.SenderID != "s1" || gcm.APIKey.Value() != "secret-k" {
		t.Errorf("unexpected gcm settings: %+v", gcm)
	}
	if strings.Contains(gcm.String(), "secret-k") {
		t.Errorf("GCM String leaked API key: %s", gcm.String())
	}
	prop, err := W7DecodeGcmPropagation2VSRaw([]byte(`{"bPropagate2VS":true}`))
	if err != nil || !prop {
		t.Errorf("W7DecodeGcmPropagation2VSRaw = (%v, %v), want (true, nil)", prop, err)
	}
	cmds, err := W7DecodeMobileCommandsLibrary(Envelope{PxgRetVal: []byte(`[{"type":"params","value":{"KLMDM_CMD_DEF_DISPLAY_NAME":"Wipe","KLMDM_CMD_FLAG":1,"KLMDM_CMD_TYPE":"wipe"}}]`)})
	if err != nil || len(cmds) != 1 || cmds[0].DisplayName != "Wipe" {
		t.Errorf("W7DecodeMobileCommandsLibrary = (%+v, %v)", cmds, err)
	}
}
