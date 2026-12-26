package kscapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestInventoryRequestBuilders(t *testing.T) {
	t.Run("GetHWInvObject", func(t *testing.T) {
		tests := []struct {
			name    string
			objID   int
			wantErr bool
		}{
			{name: "valid min", objID: 1},
			{name: "valid max int32", objID: math.MaxInt32},
			{name: "zero rejected", objID: 0, wantErr: true},
			{name: "negative rejected", objID: -1, wantErr: true},
		}
		if math.MaxInt > math.MaxInt32 {
			tests = append(tests, struct {
				name    string
				objID   int
				wantErr bool
			}{name: "overflow int32 rejected", objID: math.MaxInt32 + 1, wantErr: true})
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildGetHWInvObjectRequest(tc.objID)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("got err=%v, want ErrMalformedResponse", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected err: %v", err)
				}
				if req["nObjId"] != tc.objID {
					t.Fatalf("nObjId=%v, want %d", req["nObjId"], tc.objID)
				}
			})
		}
	})

	t.Run("ExportHWInvStorage2", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			typ     HWInvExportType
			wantErr bool
		}{
			{name: "xml", typ: HWInvExportXML},
			{name: "excel xml", typ: HWInvExportExcelXML},
			{name: "negative", typ: -1, wantErr: true},
			{name: "unknown", typ: 99, wantErr: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildExportHWInvStorage2Request(tc.typ)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("got err=%v, want ErrMalformedResponse", err)
					}
					return
				}
				if err != nil || req["eExportType"] != int(tc.typ) {
					t.Fatalf("got req=%v err=%v", req, err)
				}
			})
		}
	})

	t.Run("ExportHWInvStorageGetData", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			asyncID  string
			maxBytes int
			wantErr  bool
		}{
			{name: "valid", asyncID: "guid-1", maxBytes: 4096},
			{name: "empty id", asyncID: "", maxBytes: 1024, wantErr: true},
			{name: "whitespace id", asyncID: "   ", maxBytes: 1024, wantErr: true},
			{name: "zero size", asyncID: "guid-1", maxBytes: 0, wantErr: true},
			{name: "negative size", asyncID: "guid-1", maxBytes: -10, wantErr: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildExportHWInvStorageGetDataRequest(tc.asyncID, tc.maxBytes)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("got err=%v, want ErrMalformedResponse", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("unexpected err: %v", err)
				}
				if req["wstrAsyncId"] != tc.asyncID || req["nGetDataSize"] != tc.maxBytes {
					t.Fatalf("unexpected payload: %+v", req)
				}
				if _, wrongKey := req["wstrRequestId"]; wrongKey {
					t.Fatal("must send wstrAsyncId, not wstrRequestId")
				}
			})
		}
	})

	t.Run("ExportHWInvStorageCancel", func(t *testing.T) {
		if _, err := BuildExportHWInvStorageCancelRequest(""); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("empty async id got err=%v", err)
		}
		req, err := BuildExportHWInvStorageCancelRequest("guid-2")
		if err != nil || req["wstrAsyncId"] != "guid-2" {
			t.Fatalf("got req=%v err=%v", req, err)
		}
	})

	t.Run("GetSrvCompetitorIniFileInfoList", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			filter  CompetitorIniFilter
			wantErr bool
		}{
			{name: "all", filter: CompetitorIniAll},
			{name: "uninstall", filter: CompetitorIniUninstall},
			{name: "detect-only", filter: CompetitorIniDetectOnly},
			{name: "unknown cleaner rejected", filter: "cleaner", wantErr: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req, err := BuildGetSrvCompetitorIniFileInfoListRequest(tc.filter)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("got err=%v, want ErrMalformedResponse", err)
					}
					return
				}
				if err != nil || req["wstrType"] != string(tc.filter) {
					t.Fatalf("got req=%v err=%v", req, err)
				}
			})
		}
	})

	t.Run("HostAndDeviceIDBuilders", func(t *testing.T) {
		for _, fn := range []struct {
			name  string
			build func(string) (map[string]any, error)
			key   string
		}{
			{name: "GetHostInvProducts", build: BuildGetHostInvProductsRequest, key: "szwHostId"},
			{name: "GetHostInvPatches", build: BuildGetHostInvPatchesRequest, key: "szwHostId"},
			{name: "GetDeviceKeys3", build: BuildGetDeviceKeys3Request, key: "wstrDeviceId"},
		} {
			t.Run(fn.name, func(t *testing.T) {
				if _, err := fn.build("  "); !errors.Is(err, ErrMalformedResponse) {
					t.Fatalf("blank id got err=%v", err)
				}
				req, err := fn.build("id-123")
				if err != nil || req[fn.key] != "id-123" {
					t.Fatalf("got req=%v err=%v", req, err)
				}
			})
		}
	})

	t.Run("EmptyBuilders", func(t *testing.T) {
		for name, m := range map[string]map[string]any{
			"GetProcessingRules":            BuildGetProcessingRulesRequest(),
			"EnumDynColumns":                BuildEnumDynColumnsRequest(),
			"GetInvProductsList":            BuildGetInvProductsListRequest(),
			"GetInvPatchesList":             BuildGetInvPatchesListRequest(),
			"GetObservedApps":               BuildGetObservedAppsRequest(),
			"GetDevicesInfoForRemovedHosts": BuildGetDevicesInfoForRemovedHostsRequest(),
		} {
			if len(m) != 0 {
				t.Fatalf("%s returned non-empty map: %+v", name, m)
			}
		}
	})
}

func TestKLSTD1194AndKLDPE1186Classifiers(t *testing.T) {
	t.Run("IsHWInvExportUnsupportedState", func(t *testing.T) {
		tests := []struct {
			name string
			raw  string
			want bool
		}{
			{
				name: "live KSC 17.0.0.3992 ExportHWInvStorage2 failure",
				raw:  `{"GNRL_EA_DESCRIPTION":"Function is not implemented","KLBLAG_ERROR_INFO":{"type":"params","value":{"KLBLAG_ERROR_CODE":1194,"KLBLAG_ERROR_MODULE":"KLSTD","KLBLAG_ERROR_MSG":"Function is not implemented","KLBLAG_ERROR_SUBCODE":0}}}`,
				want: true,
			},
			{
				name: "different error code 1219",
				raw:  `{"KLBLAG_ERROR_INFO":{"type":"params","value":{"KLBLAG_ERROR_CODE":1219,"KLBLAG_ERROR_MODULE":"KLSTD"}}}`,
				want: false,
			},
			{
				name: "different module 1194",
				raw:  `{"KLBLAG_ERROR_INFO":{"type":"params","value":{"KLBLAG_ERROR_CODE":1194,"KLBLAG_ERROR_MODULE":"OTHER"}}}`,
				want: false,
			},
			{name: "empty", raw: ``, want: false},
			{name: "invalid json", raw: `{bad`, want: false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := IsHWInvExportUnsupportedState(jsontext.Value(tc.raw)); got != tc.want {
					t.Fatalf("got %t, want %t", got, tc.want)
				}
			})
		}
	})

	t.Run("IsDPEDeviceNotFound", func(t *testing.T) {
		tests := []struct {
			name string
			err  error
			want bool
		}{
			{name: "KLDPE 1186", err: &TransportError{Method: MethodGetDeviceKeys3, PxgError: &PxgError{Module: "KLDPE", Code: 1186}}, want: true},
			{name: "KLSTD 1186", err: &TransportError{Method: MethodGetHostInvProducts, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}, want: true},
			{name: "KLDPE 1187", err: &TransportError{Method: MethodGetDeviceKeys3, PxgError: &PxgError{Module: "KLDPE", Code: 1187}}, want: false},
			{name: "KLSTD 1194", err: &TransportError{Method: MethodGetDeviceKeys3, PxgError: &PxgError{Module: "KLSTD", Code: 1194}}, want: false},
			{name: "wrapped nil", err: nil, want: false},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				if got := IsDPEDeviceNotFound(tc.err); got != tc.want {
					t.Fatalf("got %t, want %t", got, tc.want)
				}
			})
		}
	})
}

func TestHWInvStorageDecoders(t *testing.T) {
	t.Run("EnumDynColumns", func(t *testing.T) {
		cols, err := DecodeEnumDynColumnsResponse([]byte(`{"arrDynColumnInfo":[]}`))
		if err != nil || len(cols) != 0 {
			t.Fatalf("empty got cols=%v err=%v", cols, err)
		}
		cols, err = DecodeEnumDynColumnsResponse([]byte(`{"arrDynColumnInfo":[{"type":"params","value":{"DynColId":"c1","DynColName":"Asset Tag"}}]}`))
		if err != nil || len(cols) != 1 || cols[0].ID != "c1" || cols[0].Name != "Asset Tag" {
			t.Fatalf("populated got cols=%+v err=%v", cols, err)
		}
		for _, bad := range []string{`{}`, `{"PxgRetVal":[]}`, `{"PxgError":{"module":"KLSTD","code":1194}}`, `{"arrDynColumnInfo":[{"type":"params","value":{"DynColId":"c1"}}]}`} {
			if _, err := DecodeEnumDynColumnsResponse([]byte(bad)); !errors.Is(err, ErrMalformedResponse) {
				t.Fatalf("bad=%s got err=%v, want ErrMalformedResponse", bad, err)
			}
		}
	})

	t.Run("GetProcessingRules", func(t *testing.T) {
		rules, err := DecodeGetProcessingRulesResponse([]byte(`{"pRules":{"AutoCorporativeByType":[]}}`))
		if err != nil || len(rules.AutoCorporativeByType) != 0 {
			t.Fatalf("empty got rules=%+v err=%v", rules, err)
		}
		rules, err = DecodeGetProcessingRulesResponse([]byte(`{"pRules":{"type":"params","value":{"AutoCorporativeByType":[0,1,3]}}}`))
		if err != nil || len(rules.AutoCorporativeByType) != 3 || rules.AutoCorporativeByType[2] != 3 {
			t.Fatalf("wrapped got rules=%+v err=%v", rules, err)
		}
		if _, err := DecodeGetProcessingRulesResponse([]byte(`{"pRules":{}}`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("missing key got err=%v", err)
		}
	})

	t.Run("GetHWInvObject", func(t *testing.T) {
		mac := base64.StdEncoding.EncodeToString([]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55})
		raw := fmt.Sprintf(`{"pObj":{"Id":7,"Type":0,"Name":"laptop-1","Corporative":true,"IsWrittenOff":false,"WriteOffDate":false,"Price":{"type":"long","value":1200},"Created":{"type":"datetime","value":"2026-12-26T05:00:00Z"},"Mac":{"type":"binary","value":%q},"DynColumns":[{"type":"params","value":{"DynColId":"c1","DynColName":"Owner","DynColData":"Alice"}}]}}`, mac)
		obj, err := DecodeGetHWInvObjectResponse([]byte(raw))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if obj.ID != 7 || obj.Name == nil || *obj.Name != "laptop-1" || obj.Price == nil || *obj.Price != 1200 ||
			obj.WriteOffDateFlag == nil || *obj.WriteOffDateFlag || !bytes.Equal(obj.Mac, []byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}) ||
			len(obj.DynColumns) != 1 || obj.DynColumns[0].Data != "Alice" {
			t.Fatalf("unexpected decoded object: %+v", obj)
		}
		if _, err := DecodeGetHWInvObjectResponse([]byte(`{"pObj":{"Name":"no-id"}}`)); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("missing Id got err=%v", err)
		}
	})

	t.Run("ExportHWInvStorageGetData", func(t *testing.T) {
		payload := []byte("<hwinv/>")
		b64 := base64.StdEncoding.EncodeToString(payload)
		chunk, err := DecodeExportHWInvStorageGetDataResponse([]byte(fmt.Sprintf(`{"pChunk":{"type":"binary","value":%q},"nGotDataSize":%d,"nDataSizeRest":12}`, b64, len(payload))))
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !bytes.Equal(chunk.Data, payload) || chunk.GotDataSize != len(payload) || chunk.RemainingBytes != 12 {
			t.Fatalf("unexpected chunk: %+v", chunk)
		}
		// Mismatched size must fail.
		if _, err := DecodeExportHWInvStorageGetDataResponse([]byte(fmt.Sprintf(`{"pChunk":{"type":"binary","value":%q},"nGotDataSize":99,"nDataSizeRest":0}`, b64))); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("size mismatch got err=%v", err)
		}
	})

	t.Run("ExportHWInvStorage2", func(t *testing.T) {
		env, err := DecodeEnvelope([]byte(`{"PxgRetVal":"D62211253DD294DBFE2A0C8443ABA636"}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		guid, err := DecodeExportHWInvStorage2Response(env)
		if err != nil || guid != "D62211253DD294DBFE2A0C8443ABA636" {
			t.Fatalf("got guid=%q err=%v", guid, err)
		}
		if _, err := DecodeExportHWInvStorage2Response(Envelope{}); !errors.Is(err, ErrMalformedResponse) {
			t.Fatalf("empty envelope got err=%v", err)
		}
	})
}

func TestInventoryApiDecoders(t *testing.T) {
	t.Run("InvProducts live GNRL_EA_PARAM_1 and doc KLEVP_EA_PARAM_1", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			body    string
			wantLen int
			wantErr bool
		}{
			{
				name:    "live empty GNRL_EA_PARAM_1",
				body:    `{"PxgRetVal":{"GNRL_EA_PARAM_1":[]}}`,
				wantLen: 0,
			},
			{
				name:    "live populated GNRL_EA_PARAM_1",
				body:    `{"PxgRetVal":{"GNRL_EA_PARAM_1":[{"type":"params","value":{"ProductID":"app-1","bIsMsi":true,"DisplayName":"Demo App","DisplayVersion":"1.2.3"}}]}}`,
				wantLen: 1,
			},
			{
				name:    "doc populated KLEVP_EA_PARAM_1",
				body:    `{"PxgRetVal":{"KLEVP_EA_PARAM_1":[{"type":"params","value":{"ProductID":"app-2","bIsMsi":false,"DisplayName":"Doc App"}}]}}`,
				wantLen: 1,
			},
			{
				name:    "missing both keys rejected",
				body:    `{"PxgRetVal":{}}`,
				wantErr: true,
			},
			{
				name:    "both keys present rejected",
				body:    `{"PxgRetVal":{"GNRL_EA_PARAM_1":[],"KLEVP_EA_PARAM_1":[]}}`,
				wantErr: true,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				env, err := DecodeEnvelope([]byte(tc.body))
				if err != nil {
					t.Fatalf("DecodeEnvelope: %v", err)
				}
				items, err := DecodeInvProductsEnvelope(env)
				if tc.wantErr {
					if !errors.Is(err, ErrMalformedResponse) {
						t.Fatalf("got err=%v, want ErrMalformedResponse", err)
					}
					return
				}
				if err != nil || len(items) != tc.wantLen {
					t.Fatalf("got items=%+v err=%v", items, err)
				}
			})
		}
	})

	t.Run("InvPatches", func(t *testing.T) {
		env, err := DecodeEnvelope([]byte(`{"PxgRetVal":{"GNRL_EA_PARAM_1":[{"type":"params","value":{"PatchID":"kb-1","ParentID":"app-1","DisplayName":"Update 1","bIsMsi":true}}]}}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		patches, err := DecodeInvPatchesEnvelope(env)
		if err != nil || len(patches) != 1 || patches[0].PatchID != "kb-1" || patches[0].ParentID == nil || *patches[0].ParentID != "app-1" {
			t.Fatalf("got patches=%+v err=%v", patches, err)
		}
	})

	t.Run("ObservedApps", func(t *testing.T) {
		env, err := DecodeEnvelope([]byte(`{"PxgRetVal":["app-1","app-2"]}`))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		apps, err := DecodeObservedAppsEnvelope(env)
		if err != nil || len(apps) != 2 || apps[1] != "app-2" {
			t.Fatalf("got apps=%+v err=%v", apps, err)
		}
	})

	t.Run("CompetitorIniFileInfoList live shape", func(t *testing.T) {
		body := `{"PxgRetVal":[{"type":"params","value":{"INIFILE_DETECT_MSI":"","INIFILE_DETECT_REGISTRY":"HKEY_LOCAL_MACHINE\\SOFTWARE\\Test","INIFILE_FILE_NAME":"ahnlab_v3_is_9_0_x64.ini","INIFILE_PRODUCT_NAME":"AhnLab V3 Internet Security 9.0 x64","INIFILE_TYPE":"detect-only"}}]}`
		env, err := DecodeEnvelope([]byte(body))
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		rows, err := DecodeSrvCompetitorIniFileInfoListEnvelope(env)
		if err != nil || len(rows) != 1 {
			t.Fatalf("got rows=%+v err=%v", rows, err)
		}
		if rows[0].FileName != "ahnlab_v3_is_9_0_x64.ini" || rows[0].Type != "detect-only" || rows[0].DetectRegistry == "" {
			t.Fatalf("unexpected row: %+v", rows[0])
		}
	})
}

func TestDpeKeyServiceDecodersAndRedaction(t *testing.T) {
	secretKey := "super-secret-fde-key-bytes"
	secretB64 := base64.StdEncoding.EncodeToString([]byte(secretKey))
	extraB64 := base64.StdEncoding.EncodeToString([]byte("extra-meta"))

	t.Run("GetDeviceKeys3 redacts decrypted key", func(t *testing.T) {
		raw := fmt.Sprintf(`{"pKeyInfos":[{"type":"params","value":{"dev_host_id":"host-1","dev_id":"dev-1","dev_name":"nvme0n1","dev_encFDEType":0,"dev_encFDEKeyTime":{"type":"datetime","value":"2026-12-26T05:00:00Z"},"dev_encFDEKey":{"type":"binary","value":%q},"dev_encFDEAdditionalData":{"type":"binary","value":%q}}}]}`, secretB64, extraB64)
		keys, err := DecodeGetDeviceKeys3Response([]byte(raw))
		if err != nil || len(keys) != 1 {
			t.Fatalf("got keys=%+v err=%v", keys, err)
		}
		if string(keys[0].Key) != secretKey {
			t.Fatal("decoded key bytes mismatch")
		}
		marshaled, err := json.Marshal(keys[0])
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		for _, rendered := range []string{keys[0].String(), keys[0].GoString(), fmt.Sprintf("%+v", keys[0]), string(marshaled)} {
			if strings.Contains(rendered, secretKey) || strings.Contains(rendered, secretB64) || strings.Contains(rendered, extraB64) {
				t.Fatalf("secret leaked in rendered output: %s", rendered)
			}
		}
	})

	t.Run("GetDevicesInfoForRemovedHosts redacts encrypted key", func(t *testing.T) {
		hashB64 := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
		empty, err := DecodeGetDevicesInfoForRemovedHostsResponse([]byte(`{"pInfos":[]}`))
		if err != nil || len(empty) != 0 {
			t.Fatalf("empty got %+v err=%v", empty, err)
		}
		raw := fmt.Sprintf(`{"pInfos":[{"type":"params","value":{"nFdeHostId":5,"binDeviceId":{"type":"binary","value":%q},"wstrDeviceId":"dev-removed","wstrName":"sda1","nType":1,"dtCreation":{"type":"datetime","value":"2026-12-26T05:00:00Z"},"imgKey":{"type":"binary","value":%q},"imgAdditionalData":{"type":"binary","value":%q}}}]}`, hashB64, secretB64, extraB64)
		rows, err := DecodeGetDevicesInfoForRemovedHostsResponse([]byte(raw))
		if err != nil || len(rows) != 1 {
			t.Fatalf("got rows=%+v err=%v", rows, err)
		}
		if rows[0].DeviceID != "dev-removed" || string(rows[0].EncryptedKey) != secretKey {
			t.Fatalf("unexpected row: %+v", rows[0])
		}
		marshaled, err := json.Marshal(rows[0])
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		for _, rendered := range []string{rows[0].String(), rows[0].GoString(), fmt.Sprintf("%+v", rows[0]), string(marshaled)} {
			if strings.Contains(rendered, secretKey) || strings.Contains(rendered, secretB64) || strings.Contains(rendered, extraB64) {
				t.Fatalf("secret leaked in rendered output: %s", rendered)
			}
		}
	})
}
