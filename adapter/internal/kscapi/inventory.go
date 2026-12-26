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
	"time"
)

// KSC OpenAPI v1.0 method paths for HWInvStorage, InventoryApi, and DpeKeyService.
// Kept here so constants.go and transport.go remain untouched until integration.
const (
	MethodGetHWInvObject                  = "/api/v1.0/HWInvStorage.GetHWInvObject"
	MethodGetProcessingRules              = "/api/v1.0/HWInvStorage.GetProcessingRules"
	MethodEnumDynColumns                  = "/api/v1.0/HWInvStorage.EnumDynColumns"
	MethodExportHWInvStorage2             = "/api/v1.0/HWInvStorage.ExportHWInvStorage2"
	MethodExportHWInvStorageGetData       = "/api/v1.0/HWInvStorage.ExportHWInvStorageGetData"
	MethodExportHWInvStorageCancel        = "/api/v1.0/HWInvStorage.ExportHWInvStorageCancel"
	MethodGetInvProductsList              = "/api/v1.0/InventoryApi.GetInvProductsList"
	MethodGetInvPatchesList               = "/api/v1.0/InventoryApi.GetInvPatchesList"
	MethodGetSrvCompetitorIniFileInfoList = "/api/v1.0/InventoryApi.GetSrvCompetitorIniFileInfoList"
	MethodGetObservedApps                 = "/api/v1.0/InventoryApi.GetObservedApps"
	MethodGetHostInvProducts              = "/api/v1.0/InventoryApi.GetHostInvProducts"
	MethodGetHostInvPatches               = "/api/v1.0/InventoryApi.GetHostInvPatches"
	MethodGetDeviceKeys3                  = "/api/v1.0/DpeKeyService.GetDeviceKeys3"
	MethodGetDevicesInfoForRemovedHosts   = "/api/v1.0/DpeKeyService.GetDevicesInfoForRemovedHosts"
)

// Inventory attribute keys verified live on KSC Linux 17.0.0.3992 or doc-sourced
// from the KSC 17 Open API reference.
const (
	// Live KSC Linux 17.0.0.3992 returns GNRL_EA_PARAM_1 for InventoryApi list
	// methods, whereas KSC 17 documentation lists KLEVP_EA_PARAM_1.
	AttrInvListLive = "GNRL_EA_PARAM_1"
	AttrInvListDoc  = "KLEVP_EA_PARAM_1"

	AttrIniFileName       = "INIFILE_FILE_NAME"
	AttrIniProductName    = "INIFILE_PRODUCT_NAME"
	AttrIniType           = "INIFILE_TYPE"
	AttrIniDetectMSI      = "INIFILE_DETECT_MSI"
	AttrIniDetectRegistry = "INIFILE_DETECT_REGISTRY"

	AttrAutoCorporativeByType = "AutoCorporativeByType"
)

// HWInvExportType selects the export format for HWInvStorage.ExportHWInvStorage2.
// Note: KSC Linux 17.0.0.3992 currently fails asynchronously with KLSTD 1194
// ("Function is not implemented") for both formats.
type HWInvExportType int

const (
	HWInvExportXML      HWInvExportType = 0
	HWInvExportExcelXML HWInvExportType = 1
)

// CompetitorIniFilter selects cleaner INI types returned by
// InventoryApi.GetSrvCompetitorIniFileInfoList.
type CompetitorIniFilter string

const (
	CompetitorIniAll        CompetitorIniFilter = ""
	CompetitorIniUninstall  CompetitorIniFilter = "uninstall"
	CompetitorIniDetectOnly CompetitorIniFilter = "detect-only"
)

// ErrHWInvExportUnsupported indicates that CheckActionState finalized an
// ExportHWInvStorage2 call with KLSTD 1194 ("Function is not implemented").
var ErrHWInvExportUnsupported = errors.New("kscapi: hardware inventory export is not implemented on this server")

// IsHWInvExportUnsupportedState reports whether finalized CheckActionState
// pStateData carries KLSTD 1194 ("Function is not implemented").
func IsHWInvExportUnsupportedState(raw jsontext.Value) bool {
	if len(raw) == 0 {
		return false
	}
	var state struct {
		ErrorInfo struct {
			Value struct {
				Module string `json:"KLBLAG_ERROR_MODULE"`
				Code   int    `json:"KLBLAG_ERROR_CODE"`
			} `json:"value"`
		} `json:"KLBLAG_ERROR_INFO"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return false
	}
	return state.ErrorInfo.Value.Module == "KLSTD" && state.ErrorInfo.Value.Code == 1194
}

// IsDPEDeviceNotFound reports whether err is a KLDPE 1186 (or KLSTD 1186)
// missing-device error from DpeKeyService.GetDeviceKeys3.
func IsDPEDeviceNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Code == 1186 && (te.PxgError.Module == "KLDPE" || te.PxgError.Module == "KLSTD")
}

// HWInvDynColumn represents one dynamic column definition from HWInvStorage.EnumDynColumns.
type HWInvDynColumn struct {
	ID   string
	Name string
}

// HWInvDynColumnValue represents one dynamic column value attached to a hardware object.
type HWInvDynColumnValue struct {
	ID   string
	Name string
	Data string
}

// HWInvProcessingRules represents HWInvStorage.GetProcessingRules output.
type HWInvProcessingRules struct {
	AutoCorporativeByType []int
}

// HWInvObject represents a hardware inventory object returned by HWInvStorage.GetHWInvObject.
// Field schemas are doc-sourced from KSC 17 OpenAPI a00492.html because the lab store was empty.
type HWInvObject struct {
	ID           int
	Type         *int
	SubType      *int
	Created      *time.Time
	LastVisible  *time.Time
	IsWrittenOff *bool
	// WriteOffDate is documented as boolean in a00492.html despite its name;
	// keep both raw representations optional until verified on a populated store.
	WriteOffDate     *time.Time
	WriteOffDateFlag *bool
	InvNum           *string
	UserName         *string
	Placement        *string
	Price            *int64
	PurchaseDate     *time.Time
	Corporative      *bool
	Name             *string
	Description      *string
	Manufacturer     *string
	SerialNumber     *string
	CPU              *string
	MemorySize       *int
	DiskSize         *int
	MotherBoard      *string
	VidPid           *string
	Capacity         *int
	Mac              []byte
	StrMac           *string
	OS               *string
	AdObject         *string
	AdObjectDN       *string
	DynColumns       []HWInvDynColumnValue
}

// HWInvExportChunk represents one chunk from HWInvStorage.ExportHWInvStorageGetData.
type HWInvExportChunk struct {
	Data           []byte
	GotDataSize    int
	RemainingBytes int
}

// InvProduct represents a software inventory application entry (a00200.html).
type InvProduct struct {
	ProductID            string
	IsMSI                *bool
	DisplayName          *string
	DisplayVersion       *string
	Publisher            *string
	InstallDate          *string
	InstallDir           *string
	Comments             *string
	HelpLink             *string
	HelpTelephone        *string
	ARPRegKey            *string
	CleanerProductName   *string
	UninstallString      *string
	QuietUninstallString *string
}

// InvPatch represents a software inventory update/patch entry (a00201.html).
type InvPatch struct {
	PatchID              string
	IsMSI                *bool
	ParentID             *string
	DisplayName          *string
	DisplayVersion       *string
	Publisher            *string
	InstallDate          *string
	Comments             *string
	HelpLink             *string
	HelpTelephone        *string
	Classification       *string
	MoreInfoURL          *string
	UninstallString      *string
	QuietUninstallString *string
}

// CompetitorIniFileInfo represents one entry from InventoryApi.GetSrvCompetitorIniFileInfoList.
// DetectMSI and DetectRegistry are live-verified undocumented keys on KSC Linux 17.0.0.3992.
type CompetitorIniFileInfo struct {
	FileName       string
	ProductName    string
	Type           string
	DetectMSI      string
	DetectRegistry string
}

// FDEHostDeviceKey represents one entry from DpeKeyService.GetDeviceKeys3.
// Key and AdditionalData carry sensitive decrypted key material and are redacted
// from JSON serialization and formatting helpers.
type FDEHostDeviceKey struct {
	HostID          string
	HostDisplayName *string
	HostNetBIOSName *string
	HostFQDN        *string
	HostIP          *int64
	DeviceID        string
	Name            *string
	Description     *string
	SerialNumber    *string
	Type            *int
	KeyTime         *time.Time
	Key             []byte `json:"-"`
	AdditionalData  []byte `json:"-"`
}

func (k FDEHostDeviceKey) String() string {
	return fmt.Sprintf("FDEHostDeviceKey{DeviceID:%q, HostID:%q, HasKey:%t}", k.DeviceID, k.HostID, len(k.Key) > 0)
}
func (k FDEHostDeviceKey) GoString() string { return k.String() }

// FDERemovedHostDevice represents one entry from DpeKeyService.GetDevicesInfoForRemovedHosts.
// EncryptedKey and AdditionalData are redacted from JSON serialization and formatting helpers.
type FDERemovedHostDevice struct {
	FDEHostID      *int
	DeviceIDHash   []byte
	DeviceID       string
	Name           *string
	Description    *string
	SerialNumber   *string
	Type           *int
	CreatedAt      *time.Time
	EncryptedKey   []byte `json:"-"`
	AdditionalData []byte `json:"-"`
}

func (d FDERemovedHostDevice) String() string {
	return fmt.Sprintf("FDERemovedHostDevice{DeviceID:%q, HasEncryptedKey:%t}", d.DeviceID, len(d.EncryptedKey) > 0)
}
func (d FDERemovedHostDevice) GoString() string { return d.String() }

// Request builders with live-verified parameter names and constraints.

func BuildGetHWInvObjectRequest(objID int) (map[string]any, error) {
	if objID <= 0 || int64(objID) > math.MaxInt32 {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"nObjId": objID}, nil
}

func BuildGetProcessingRulesRequest() map[string]any {
	return map[string]any{}
}

func BuildEnumDynColumnsRequest() map[string]any {
	return map[string]any{}
}

func BuildExportHWInvStorage2Request(exportType HWInvExportType) (map[string]any, error) {
	if exportType != HWInvExportXML && exportType != HWInvExportExcelXML {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"eExportType": int(exportType)}, nil
}

func BuildExportHWInvStorageGetDataRequest(asyncID string, maxBytes int) (map[string]any, error) {
	if strings.TrimSpace(asyncID) == "" || maxBytes <= 0 || int64(maxBytes) > math.MaxInt32 {
		return nil, ErrMalformedResponse
	}
	// Live KSC expects wire key wstrAsyncId even though its validation error
	// message refers to "wstrRequestId".
	return map[string]any{"wstrAsyncId": asyncID, "nGetDataSize": maxBytes}, nil
}

func BuildExportHWInvStorageCancelRequest(asyncID string) (map[string]any, error) {
	if strings.TrimSpace(asyncID) == "" {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"wstrAsyncId": asyncID}, nil
}

func BuildGetInvProductsListRequest() map[string]any {
	return map[string]any{}
}

func BuildGetInvPatchesListRequest() map[string]any {
	return map[string]any{}
}

func BuildGetObservedAppsRequest() map[string]any {
	return map[string]any{}
}

func BuildGetSrvCompetitorIniFileInfoListRequest(filter CompetitorIniFilter) (map[string]any, error) {
	switch filter {
	case CompetitorIniAll, CompetitorIniUninstall, CompetitorIniDetectOnly:
		return map[string]any{"wstrType": string(filter)}, nil
	default:
		return nil, ErrMalformedResponse
	}
}

func BuildGetHostInvProductsRequest(hostID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"szwHostId": hostID}, nil
}

func BuildGetHostInvPatchesRequest(hostID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"szwHostId": hostID}, nil
}

func BuildGetDeviceKeys3Request(deviceID string) (map[string]any, error) {
	if strings.TrimSpace(deviceID) == "" {
		return nil, ErrMalformedResponse
	}
	return map[string]any{"wstrDeviceId": deviceID}, nil
}

func BuildGetDevicesInfoForRemovedHostsRequest() map[string]any {
	return map[string]any{}
}

// Response decoders.
// Methods returning top-level out-parameters instead of PxgRetVal accept raw HTTP
// JSON bytes so callers are not blocked by transport.go's PxgRetVal check.

// DecodeEnumDynColumnsResponse decodes {"arrDynColumnInfo": [...]}.
func DecodeEnumDynColumnsResponse(body []byte) ([]HWInvDynColumn, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return nil, err
	}
	raw, ok := top["arrDynColumnInfo"]
	if !ok || raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := invDecodeParamObjectArray(raw)
	if err != nil {
		return nil, err
	}
	out := make([]HWInvDynColumn, 0, len(items))
	for _, m := range items {
		id, _, err := optionalString(m["DynColId"])
		if err != nil || id == nil {
			return nil, ErrMalformedResponse
		}
		name, _, err := optionalString(m["DynColName"])
		if err != nil || name == nil {
			return nil, ErrMalformedResponse
		}
		out = append(out, HWInvDynColumn{ID: *id, Name: *name})
	}
	return out, nil
}

// DecodeGetProcessingRulesResponse decodes {"pRules": {"AutoCorporativeByType": [...]}}.
func DecodeGetProcessingRulesResponse(body []byte) (HWInvProcessingRules, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return HWInvProcessingRules{}, err
	}
	rulesRaw, ok := top["pRules"]
	if !ok {
		return HWInvProcessingRules{}, ErrMalformedResponse
	}
	rulesMap, err := invUnwrapParamObject(rulesRaw)
	if err != nil {
		return HWInvProcessingRules{}, err
	}
	arrRaw, ok := rulesMap[AttrAutoCorporativeByType]
	if !ok || arrRaw.Kind() != '[' {
		return HWInvProcessingRules{}, ErrMalformedResponse
	}
	var elems []jsontext.Value
	if err := json.Unmarshal(arrRaw, &elems); err != nil {
		return HWInvProcessingRules{}, ErrMalformedResponse
	}
	types := make([]int, 0, len(elems))
	for _, el := range elems {
		v, err := optionalInt(el)
		if err != nil || v == nil {
			return HWInvProcessingRules{}, ErrMalformedResponse
		}
		types = append(types, *v)
	}
	return HWInvProcessingRules{AutoCorporativeByType: types}, nil
}

// DecodeGetHWInvObjectResponse decodes {"pObj": {...}}.
func DecodeGetHWInvObjectResponse(body []byte) (HWInvObject, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return HWInvObject{}, err
	}
	objRaw, ok := top["pObj"]
	if !ok {
		return HWInvObject{}, ErrMalformedResponse
	}
	m, err := invUnwrapParamObject(objRaw)
	if err != nil {
		return HWInvObject{}, err
	}
	id, err := optionalInt(m["Id"])
	if err != nil || id == nil {
		return HWInvObject{}, ErrMalformedResponse
	}
	out := HWInvObject{ID: *id}
	if out.Type, err = optionalInt(m["Type"]); err != nil {
		return HWInvObject{}, err
	}
	if out.SubType, err = optionalInt(m["SubType"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Created, _, err = optionalDateTime(m["Created"]); err != nil {
		return HWInvObject{}, err
	}
	if out.LastVisible, _, err = optionalDateTime(m["LastVisible"]); err != nil {
		return HWInvObject{}, err
	}
	if out.IsWrittenOff, err = invOptionalBool(m["IsWrittenOff"]); err != nil {
		return HWInvObject{}, err
	}
	if rawWO := m["WriteOffDate"]; len(rawWO) > 0 && rawWO.Kind() != 'n' {
		switch rawWO.Kind() {
		case 't', 'f':
			if out.WriteOffDateFlag, err = invOptionalBool(rawWO); err != nil {
				return HWInvObject{}, err
			}
		case '{':
			if out.WriteOffDate, _, err = optionalDateTime(rawWO); err != nil {
				return HWInvObject{}, err
			}
		default:
			return HWInvObject{}, ErrMalformedResponse
		}
	}
	if out.InvNum, _, err = optionalString(m["InvNum"]); err != nil {
		return HWInvObject{}, err
	}
	if out.UserName, _, err = optionalString(m["UserName"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Placement, _, err = optionalString(m["Placement"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Price, err = invOptionalInt64(m["Price"]); err != nil {
		return HWInvObject{}, err
	}
	if out.PurchaseDate, _, err = optionalDateTime(m["PurchaseDate"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Corporative, err = invOptionalBool(m["Corporative"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Name, _, err = optionalString(m["Name"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Description, _, err = optionalString(m["Description"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Manufacturer, _, err = optionalString(m["Manufacturer"]); err != nil {
		return HWInvObject{}, err
	}
	if out.SerialNumber, _, err = optionalString(m["SerialNumber"]); err != nil {
		return HWInvObject{}, err
	}
	if out.CPU, _, err = optionalString(m["CPU"]); err != nil {
		return HWInvObject{}, err
	}
	if out.MemorySize, err = optionalInt(m["MemorySize"]); err != nil {
		return HWInvObject{}, err
	}
	if out.DiskSize, err = optionalInt(m["DiskSize"]); err != nil {
		return HWInvObject{}, err
	}
	if out.MotherBoard, _, err = optionalString(m["MotherBoard"]); err != nil {
		return HWInvObject{}, err
	}
	if out.VidPid, _, err = optionalString(m["VidPid"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Capacity, err = optionalInt(m["Capacity"]); err != nil {
		return HWInvObject{}, err
	}
	if out.Mac, err = invOptionalBinary(m["Mac"]); err != nil {
		return HWInvObject{}, err
	}
	if out.StrMac, _, err = optionalString(m["StrMac"]); err != nil {
		return HWInvObject{}, err
	}
	if out.OS, _, err = optionalString(m["OS"]); err != nil {
		return HWInvObject{}, err
	}
	if out.AdObject, _, err = optionalString(m["AdObject"]); err != nil {
		return HWInvObject{}, err
	}
	if out.AdObjectDN, _, err = optionalString(m["AdObjectDN"]); err != nil {
		return HWInvObject{}, err
	}
	if rawCols := m["DynColumns"]; len(rawCols) > 0 && rawCols.Kind() != 'n' {
		items, err := invDecodeParamObjectArray(rawCols)
		if err != nil {
			return HWInvObject{}, err
		}
		out.DynColumns = make([]HWInvDynColumnValue, 0, len(items))
		for _, col := range items {
			colID, _, err := optionalString(col["DynColId"])
			if err != nil || colID == nil {
				return HWInvObject{}, ErrMalformedResponse
			}
			colName, _, err := optionalString(col["DynColName"])
			if err != nil {
				return HWInvObject{}, err
			}
			colData, _, err := optionalString(col["DynColData"])
			if err != nil {
				return HWInvObject{}, err
			}
			entry := HWInvDynColumnValue{ID: *colID}
			if colName != nil {
				entry.Name = *colName
			}
			if colData != nil {
				entry.Data = *colData
			}
			out.DynColumns = append(out.DynColumns, entry)
		}
	}
	return out, nil
}

// DecodeExportHWInvStorage2Response extracts the async action GUID from PxgRetVal.
func DecodeExportHWInvStorage2Response(env Envelope) (string, error) {
	if env.PxgError != nil {
		return "", ErrMalformedResponse
	}
	guid, present, isNull, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !present || isNull || guid == "" {
		return "", ErrMalformedResponse
	}
	return guid, nil
}

// DecodeExportHWInvStorageGetDataResponse decodes pChunk, nGotDataSize, and nDataSizeRest.
func DecodeExportHWInvStorageGetDataResponse(body []byte) (HWInvExportChunk, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return HWInvExportChunk{}, err
	}
	got, err := optionalInt(top["nGotDataSize"])
	if err != nil || got == nil || *got < 0 {
		return HWInvExportChunk{}, ErrMalformedResponse
	}
	rest, err := optionalInt(top["nDataSizeRest"])
	if err != nil || rest == nil || *rest < 0 {
		return HWInvExportChunk{}, ErrMalformedResponse
	}
	data, err := invOptionalBinary(top["pChunk"])
	if err != nil {
		return HWInvExportChunk{}, err
	}
	if len(data) != *got {
		return HWInvExportChunk{}, ErrMalformedResponse
	}
	return HWInvExportChunk{
		Data:           data,
		GotDataSize:    *got,
		RemainingBytes: *rest,
	}, nil
}

// DecodeInvProductsEnvelope decodes InventoryApi.GetInvProductsList and GetHostInvProducts.
// Accepts live GNRL_EA_PARAM_1 or documented KLEVP_EA_PARAM_1 (but not both or neither).
func DecodeInvProductsEnvelope(env Envelope) ([]InvProduct, error) {
	items, err := invDecodeListEnvelope(env)
	if err != nil {
		return nil, err
	}
	out := make([]InvProduct, 0, len(items))
	for _, m := range items {
		pid, _, err := optionalString(m["ProductID"])
		if err != nil || pid == nil || *pid == "" {
			return nil, ErrMalformedResponse
		}
		p := InvProduct{ProductID: *pid}
		if p.IsMSI, err = invOptionalBool(m["bIsMsi"]); err != nil {
			return nil, err
		}
		if p.DisplayName, _, err = optionalString(m["DisplayName"]); err != nil {
			return nil, err
		}
		if p.DisplayVersion, _, err = optionalString(m["DisplayVersion"]); err != nil {
			return nil, err
		}
		if p.Publisher, _, err = optionalString(m["Publisher"]); err != nil {
			return nil, err
		}
		if p.InstallDate, _, err = optionalString(m["InstallDate"]); err != nil {
			return nil, err
		}
		if p.InstallDir, _, err = optionalString(m["InstallDir"]); err != nil {
			return nil, err
		}
		if p.Comments, _, err = optionalString(m["Comments"]); err != nil {
			return nil, err
		}
		if p.HelpLink, _, err = optionalString(m["HelpLink"]); err != nil {
			return nil, err
		}
		if p.HelpTelephone, _, err = optionalString(m["HelpTelephone"]); err != nil {
			return nil, err
		}
		if p.ARPRegKey, _, err = optionalString(m["ARPRegKey"]); err != nil {
			return nil, err
		}
		if p.CleanerProductName, _, err = optionalString(m["CleanerProductName"]); err != nil {
			return nil, err
		}
		if p.UninstallString, _, err = optionalString(m["UninstallString"]); err != nil {
			return nil, err
		}
		if p.QuietUninstallString, _, err = optionalString(m["QuietUninstallString"]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// DecodeInvPatchesEnvelope decodes InventoryApi.GetInvPatchesList and GetHostInvPatches.
// Accepts live GNRL_EA_PARAM_1 or documented KLEVP_EA_PARAM_1 (but not both or neither).
func DecodeInvPatchesEnvelope(env Envelope) ([]InvPatch, error) {
	items, err := invDecodeListEnvelope(env)
	if err != nil {
		return nil, err
	}
	out := make([]InvPatch, 0, len(items))
	for _, m := range items {
		pid, _, err := optionalString(m["PatchID"])
		if err != nil || pid == nil || *pid == "" {
			return nil, ErrMalformedResponse
		}
		p := InvPatch{PatchID: *pid}
		if p.IsMSI, err = invOptionalBool(m["bIsMsi"]); err != nil {
			return nil, err
		}
		if p.ParentID, _, err = optionalString(m["ParentID"]); err != nil {
			return nil, err
		}
		if p.DisplayName, _, err = optionalString(m["DisplayName"]); err != nil {
			return nil, err
		}
		if p.DisplayVersion, _, err = optionalString(m["DisplayVersion"]); err != nil {
			return nil, err
		}
		if p.Publisher, _, err = optionalString(m["Publisher"]); err != nil {
			return nil, err
		}
		if p.InstallDate, _, err = optionalString(m["InstallDate"]); err != nil {
			return nil, err
		}
		if p.Comments, _, err = optionalString(m["Comments"]); err != nil {
			return nil, err
		}
		if p.HelpLink, _, err = optionalString(m["HelpLink"]); err != nil {
			return nil, err
		}
		if p.HelpTelephone, _, err = optionalString(m["HelpTelephone"]); err != nil {
			return nil, err
		}
		if p.Classification, _, err = optionalString(m["Classification"]); err != nil {
			return nil, err
		}
		if p.MoreInfoURL, _, err = optionalString(m["MoreInfoURL"]); err != nil {
			return nil, err
		}
		if p.UninstallString, _, err = optionalString(m["UninstallString"]); err != nil {
			return nil, err
		}
		if p.QuietUninstallString, _, err = optionalString(m["QuietUninstallString"]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// DecodeObservedAppsEnvelope decodes InventoryApi.GetObservedApps PxgRetVal string array.
func DecodeObservedAppsEnvelope(env Envelope) ([]string, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var apps []string
	if err := json.Unmarshal(env.PxgRetVal, &apps); err != nil {
		return nil, ErrMalformedResponse
	}
	return apps, nil
}

// DecodeSrvCompetitorIniFileInfoListEnvelope decodes InventoryApi.GetSrvCompetitorIniFileInfoList.
func DecodeSrvCompetitorIniFileInfoListEnvelope(env Envelope) ([]CompetitorIniFileInfo, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := invDecodeParamObjectArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]CompetitorIniFileInfo, 0, len(items))
	for _, m := range items {
		fileName, _, err := optionalString(m[AttrIniFileName])
		if err != nil || fileName == nil {
			return nil, ErrMalformedResponse
		}
		productName, _, err := optionalString(m[AttrIniProductName])
		if err != nil || productName == nil {
			return nil, ErrMalformedResponse
		}
		iniType, _, err := optionalString(m[AttrIniType])
		if err != nil || iniType == nil {
			return nil, ErrMalformedResponse
		}
		detectMSI, _, err := optionalString(m[AttrIniDetectMSI])
		if err != nil {
			return nil, err
		}
		detectReg, _, err := optionalString(m[AttrIniDetectRegistry])
		if err != nil {
			return nil, err
		}
		entry := CompetitorIniFileInfo{
			FileName:    *fileName,
			ProductName: *productName,
			Type:        *iniType,
		}
		if detectMSI != nil {
			entry.DetectMSI = *detectMSI
		}
		if detectReg != nil {
			entry.DetectRegistry = *detectReg
		}
		out = append(out, entry)
	}
	return out, nil
}

// DecodeGetDeviceKeys3Response decodes {"pKeyInfos": [...]}.
func DecodeGetDeviceKeys3Response(body []byte) ([]FDEHostDeviceKey, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return nil, err
	}
	raw, ok := top["pKeyInfos"]
	if !ok || raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := invDecodeParamObjectArray(raw)
	if err != nil {
		return nil, err
	}
	out := make([]FDEHostDeviceKey, 0, len(items))
	for _, m := range items {
		hostID, _, err := optionalString(m["dev_host_id"])
		if err != nil || hostID == nil {
			return nil, ErrMalformedResponse
		}
		deviceID, _, err := optionalString(m["dev_id"])
		if err != nil || deviceID == nil {
			return nil, ErrMalformedResponse
		}
		k := FDEHostDeviceKey{HostID: *hostID, DeviceID: *deviceID}
		if k.HostDisplayName, _, err = optionalString(m["dev_host_displayname"]); err != nil {
			return nil, err
		}
		if k.HostNetBIOSName, _, err = optionalString(m["dev_host_netbiosname"]); err != nil {
			return nil, err
		}
		if k.HostFQDN, _, err = optionalString(m["dev_host_fqdn"]); err != nil {
			return nil, err
		}
		if k.HostIP, err = invOptionalInt64(m["dev_host_ip"]); err != nil {
			return nil, err
		}
		if k.Name, _, err = optionalString(m["dev_name"]); err != nil {
			return nil, err
		}
		if k.Description, _, err = optionalString(m["dev_descr"]); err != nil {
			return nil, err
		}
		if k.SerialNumber, _, err = optionalString(m["dev_serialnum"]); err != nil {
			return nil, err
		}
		if k.Type, err = optionalInt(m["dev_encFDEType"]); err != nil {
			return nil, err
		}
		if k.KeyTime, _, err = optionalDateTime(m["dev_encFDEKeyTime"]); err != nil {
			return nil, err
		}
		if k.Key, err = invOptionalBinary(m["dev_encFDEKey"]); err != nil {
			return nil, err
		}
		if k.AdditionalData, err = invOptionalBinary(m["dev_encFDEAdditionalData"]); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, nil
}

// DecodeGetDevicesInfoForRemovedHostsResponse decodes {"pInfos": [...]}.
func DecodeGetDevicesInfoForRemovedHostsResponse(body []byte) ([]FDERemovedHostDevice, error) {
	top, err := invDecodeOutObject(body)
	if err != nil {
		return nil, err
	}
	raw, ok := top["pInfos"]
	if !ok || raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := invDecodeParamObjectArray(raw)
	if err != nil {
		return nil, err
	}
	out := make([]FDERemovedHostDevice, 0, len(items))
	for _, m := range items {
		deviceID, _, err := optionalString(m["wstrDeviceId"])
		if err != nil || deviceID == nil {
			return nil, ErrMalformedResponse
		}
		d := FDERemovedHostDevice{DeviceID: *deviceID}
		if d.FDEHostID, err = optionalInt(m["nFdeHostId"]); err != nil {
			return nil, err
		}
		if d.DeviceIDHash, err = invOptionalBinary(m["binDeviceId"]); err != nil {
			return nil, err
		}
		if d.Name, _, err = optionalString(m["wstrName"]); err != nil {
			return nil, err
		}
		if d.Description, _, err = optionalString(m["wstrDescr"]); err != nil {
			return nil, err
		}
		if d.SerialNumber, _, err = optionalString(m["wstrSerialNum"]); err != nil {
			return nil, err
		}
		if d.Type, err = optionalInt(m["nType"]); err != nil {
			return nil, err
		}
		if d.CreatedAt, _, err = optionalDateTime(m["dtCreation"]); err != nil {
			return nil, err
		}
		if d.EncryptedKey, err = invOptionalBinary(m["imgKey"]); err != nil {
			return nil, err
		}
		if d.AdditionalData, err = invOptionalBinary(m["imgAdditionalData"]); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// Internal decoding helpers.

func invDecodeOutObject(body []byte) (map[string]jsontext.Value, error) {
	var top map[string]jsontext.Value
	if err := json.Unmarshal(body, &top); err != nil || top == nil {
		return nil, ErrMalformedResponse
	}
	if _, hasErr := top["PxgError"]; hasErr {
		return nil, ErrMalformedResponse
	}
	return top, nil
}

func invDecodeListEnvelope(env Envelope) ([]map[string]jsontext.Value, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	params, err := invUnwrapParamObject(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	liveArr, hasLive := params[AttrInvListLive]
	docArr, hasDoc := params[AttrInvListDoc]
	if hasLive == hasDoc {
		return nil, ErrMalformedResponse
	}
	raw := liveArr
	if hasDoc {
		raw = docArr
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	return invDecodeParamObjectArray(raw)
}

func invUnwrapParamObject(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	if len(m) == 2 {
		if tRaw, okT := m["type"]; okT {
			if vRaw, okV := m["value"]; okV {
				var t string
				if err := json.Unmarshal(tRaw, &t); err == nil && t == "params" {
					var inner map[string]jsontext.Value
					if err := json.Unmarshal(vRaw, &inner); err != nil || inner == nil {
						return nil, ErrMalformedResponse
					}
					return inner, nil
				}
			}
		}
	}
	return m, nil
}

func invDecodeParamObjectArray(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.ReadToken(); err != nil || tok.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	out := make([]map[string]jsontext.Value, 0)
	for dec.PeekKind() != ']' {
		var item struct {
			Type  string                    `json:"type"`
			Value map[string]jsontext.Value `json:"value"`
		}
		if err := json.UnmarshalDecode(dec, &item); err != nil || item.Type != "params" || item.Value == nil {
			return nil, ErrMalformedResponse
		}
		out = append(out, item.Value)
	}
	if _, err := dec.ReadToken(); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func invOptionalBool(raw jsontext.Value) (*bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, ErrMalformedResponse
	}
	return &v, nil
}

func invOptionalInt64(raw jsontext.Value) (*int64, error) {
	v, present, isNull, err := DecodePxgInt64(raw)
	if err != nil {
		return nil, errors.Join(ErrMalformedResponse, err)
	}
	if !present || isNull {
		return nil, nil
	}
	return &v, nil
}

func invOptionalBinary(raw jsontext.Value) ([]byte, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var wrapped struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "binary" {
		return nil, ErrMalformedResponse
	}
	decoded, err := base64.StdEncoding.DecodeString(wrapped.Value)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return decoded, nil
}
