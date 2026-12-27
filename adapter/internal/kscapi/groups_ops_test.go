package kscapi

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestGroupsExtOpsDispatchAndReplaySafety(t *testing.T) {
	var expiredOnce atomic.Bool
	var addTagCalls atomic.Int32
	client, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{})
		},
		"CustomParams.GetSettingsAndParams": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{"pSettings":{"enabled":false,"control_modes":0},"pParams":[]}`))
		},
		"HostTagsRulesApi.GetRules": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{"PxgRetVal":null}`))
		},
		"NlaDefinedNetworks.GetNetworksList": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{"pNetworks":null}`))
		},
		"HWInvStorage.EnumDynColumns": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{"arrDynColumnInfo":[{"type":"params","value":{"DynColId":"c1","DynColName":"Asset"}}]}`))
		},
		"InventoryApi.GetSrvCompetitorIniFileInfoList": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{"PxgRetVal":[{"type":"params","value":{"INIFILE_FILE_NAME":"a.ini","INIFILE_PRODUCT_NAME":"Test","INIFILE_TYPE":"uninstall"}}]}`))
		},
		"HostsTags.ListTags.AddTag": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			n := addTagCalls.Add(1)
			if n == 1 && !expiredOnce.Swap(true) {
				w.Header().Set("WWW-Authenticate", `KSCBasic realm="KSC"`)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{}`))
		},
	}, time.Now)
	defer func() { _ = client.Close(context.Background()) }()

	budget := &Budget{MaxRPCs: 20, MaxBytes: 2 << 20, ReserveRPCs: 2, ReserveBytes: 4096}
	ctx := context.Background()

	cfg, err := client.GetCustomParamsSettings(ctx, budget, CustomParamOSTypeAndroid)
	if err != nil || cfg.Settings.Enabled {
		t.Fatalf("GetCustomParamsSettings = %+v, %v", cfg, err)
	}
	rules, err := client.ListTagRules(ctx, budget, nil)
	if err != nil || len(rules) != 0 {
		t.Fatalf("ListTagRules = %+v, %v", rules, err)
	}
	nets, err := client.ListNlaNetworks(ctx, budget)
	if err != nil || len(nets) != 0 {
		t.Fatalf("ListNlaNetworks = %+v, %v", nets, err)
	}
	cols, err := client.EnumHWInvDynColumns(ctx, budget)
	if err != nil || len(cols) != 1 || cols[0].ID != "c1" {
		t.Fatalf("EnumHWInvDynColumns = %+v, %v", cols, err)
	}
	inis, err := client.ListCompetitorIniFiles(ctx, budget, CompetitorIniAll)
	if err != nil || len(inis) != 1 || inis[0].FileName != "a.ini" {
		t.Fatalf("ListCompetitorIniFiles = %+v, %v", inis, err)
	}

	// Verify replayUnsafe mutation is NEVER auto-replayed on expired session.
	err = client.ListAddTag(ctx, budget, ListTagHosts, "prod")
	if err == nil {
		t.Fatal("expected expired session error on replayUnsafe ListAddTag")
	}
	if got := addTagCalls.Load(); got != 1 {
		t.Fatalf("replayUnsafe ListAddTag called %d times, want 1", got)
	}
}
