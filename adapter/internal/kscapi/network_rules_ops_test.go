package kscapi

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func traceIDForTest() [16]byte { return [16]byte{9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9} }

func TestGroupsClosureOpsDispatch(t *testing.T) {
	var calls []string
	record := func(name, body string) ktest.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, name)
			_, _ = w.Write([]byte(body))
		}
	}
	client, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{}`))
		},
		"HostMoveRules.UpdateRule":    record("HostMoveRules.UpdateRule", `{}`),
		"HostMoveRules.UpdateRules":   record("HostMoveRules.UpdateRules", `{}`),
		"HostMoveRules.SetRulesOrder": record("HostMoveRules.SetRulesOrder", `{}`),
		"ScanDiapasons.UpdateDiapason": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "ScanDiapasons.UpdateDiapason")
			_, _ = w.Write([]byte(`{"PxgRetVal":true}`))
		},
		"ScanDiapasons.NotifyDpnsTask": record("ScanDiapasons.NotifyDpnsTask", `{}`),
		"NlaDefinedNetworks.AddNetwork": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "NlaDefinedNetworks.AddNetwork")
			_, _ = w.Write([]byte(`{"PxgRetVal":42}`))
		},
		"NlaDefinedNetworks.SetNetworkInfo": record("NlaDefinedNetworks.SetNetworkInfo", `{}`),
		"SubnetMasks.CreateSubnet": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "SubnetMasks.CreateSubnet")
			_, _ = w.Write([]byte(`{"PxgRetVal":"lab-subnet"}`))
		},
		"SubnetMasks.ModifySubnet": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "SubnetMasks.ModifySubnet")
			_, _ = w.Write([]byte(`{"PxgRetVal":"lab-subnet"}`))
		},
		"SubnetMasks.DeleteSubnet": record("SubnetMasks.DeleteSubnet", `{}`),
		"AdHosts.UpdateOU":         record("AdHosts.UpdateOU", `{}`),
		"AdHosts.AddOU":            record("AdHosts.AddOU", `{}`),
		"AdHosts.RemoveOU":         record("AdHosts.RemoveOU", `{}`),
		// Iterator creation + chunk + release for ScanDiapasons.GetDiapasons.
		"ScanDiapasons.GetDiapasons": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "ScanDiapasons.GetDiapasons")
			_, _ = w.Write([]byte(`{"PxgRetVal":"acc-di"}`))
		},
		"ChunkAccessor.GetItemsCount": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "ChunkAccessor.GetItemsCount")
			_, _ = w.Write([]byte(`{"PxgRetVal":1}`))
		},
		"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "ChunkAccessor.GetItemsChunk")
			_, _ = w.Write([]byte(`{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":{"KLDPNS_ID":7,"KLDPNS_DN":"range-a"}}]}}`))
		},
		"ChunkAccessor.Release": record("ChunkAccessor.Release", `{}`),
		"AdHosts.FindAdGroups": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "AdHosts.FindAdGroups")
			_, _ = w.Write([]byte(`{"PxgRetVal":0,"wstrIterator":"acc-ag"}`))
		},
	}, time.Now)
	defer func() { _ = client.Close(context.Background()) }()

	budget := &Budget{MaxRPCs: 100, MaxBytes: 4 << 20, ReserveRPCs: 4, ReserveBytes: 8192}
	ctx := context.Background()
	tid := traceIDForTest()
	ruleName := "rule-x"
	if err := client.UpdateHostMoveRule(ctx, budget, 5, HostMoveRuleInput{Name: &ruleName}); err != nil {
		t.Fatalf("UpdateHostMoveRule: %v", err)
	}
	rules := []HostMoveRuleInput{{ID: ptrInt(5), Name: &ruleName}}
	if err := client.UpdateHostMoveRules(ctx, budget, rules); err != nil {
		t.Fatalf("UpdateHostMoveRules: %v", err)
	}
	if err := client.SetHostMoveRulesOrder(ctx, budget, []int{5, 3}); err != nil {
		t.Fatalf("SetHostMoveRulesOrder: %v", err)
	}
	res, err := client.UpdateScanDiapason(ctx, budget, 7, ScanDiapasonInput{Name: &ruleName})
	if err != nil || !res.Updated {
		t.Fatalf("UpdateScanDiapason = %+v, %v", res, err)
	}
	if err := client.NotifyDpnsTask(ctx, budget); err != nil {
		t.Fatalf("NotifyDpnsTask: %v", err)
	}
	id, err := client.AddNlaNetwork(ctx, budget, "lab-net")
	if err != nil || id != 42 {
		t.Fatalf("AddNlaNetwork = %d, %v", id, err)
	}
	if err := client.SetNlaNetworkInfo(ctx, budget, NlaNetworkInput{ID: 42, Name: &ruleName}); err != nil {
		t.Fatalf("SetNlaNetworkInfo: %v", err)
	}
	name := "lab-subnet"
	ipLE, err := EncodeIPv4LittleEndian(mustAddr("10.0.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	maskLE, err := EncodeIPv4LittleEndian(mustAddr("255.255.255.0"))
	if err != nil {
		t.Fatal(err)
	}
	sname, err := client.CreateSubnet(ctx, budget, SubnetSettings{IPAddress: &ipLE, Mask: &maskLE, Name: &name})
	if err != nil || sname != "lab-subnet" {
		t.Fatalf("CreateSubnet = %q, %v", sname, err)
	}
	if _, err := client.ModifySubnet(ctx, budget, ipLE, maskLE, SubnetSettings{Name: &name}); err != nil {
		t.Fatalf("ModifySubnet: %v", err)
	}
	if err := client.DeleteSubnet(ctx, budget, ipLE, maskLE); err != nil {
		t.Fatalf("DeleteSubnet: %v", err)
	}
	if err := client.UpdateAdOU(ctx, budget, 3, 1); err != nil {
		t.Fatalf("UpdateAdOU: %v", err)
	}
	if err := client.AddAdOU(ctx, budget, "guid-1", "guid-0"); err != nil {
		t.Fatalf("AddAdOU: %v", err)
	}
	if err := client.RemoveAdOU(ctx, budget, "guid-1"); err != nil {
		t.Fatalf("RemoveAdOU: %v", err)
	}
	diaps, err := client.ListScanDiapasons(ctx, budget, tid, nil)
	if err != nil || len(diaps) != 1 || diaps[0].ID == nil || *diaps[0].ID != 7 {
		t.Fatalf("ListScanDiapasons = %+v, %v", diaps, err)
	}
	groups, err := client.FindAdGroups(ctx, budget, tid, nil, nil, nil)
	if err != nil || len(groups) != 0 {
		t.Fatalf("FindAdGroups = %+v, %v", groups, err)
	}
	joined := strings.Join(calls, ",")
	for _, want := range []string{
		"HostMoveRules.UpdateRule", "HostMoveRules.UpdateRules", "HostMoveRules.SetRulesOrder",
		"ScanDiapasons.UpdateDiapason", "ScanDiapasons.NotifyDpnsTask",
		"NlaDefinedNetworks.AddNetwork", "NlaDefinedNetworks.SetNetworkInfo",
		"SubnetMasks.CreateSubnet", "SubnetMasks.ModifySubnet", "SubnetMasks.DeleteSubnet",
		"AdHosts.UpdateOU", "AdHosts.AddOU", "AdHosts.RemoveOU",
		"ScanDiapasons.GetDiapasons", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release",
		"AdHosts.FindAdGroups",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing native call %s in %s", want, joined)
		}
	}
}

func ptrInt(v int) *int { return &v }

func mustAddr(s string) netip.Addr { return netip.MustParseAddr(s) }
