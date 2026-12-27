package kscapi

import "time"

const (
	MethodUpdatesGetInfo          = "/api/v1.0/Updates.GetUpdatesInfo"
	MethodUpdatesGetAvailableInfo = "/api/v1.0/Updates.GetAvailableUpdatesInfo"
	MethodUpdatesRemove           = "/api/v1.0/Updates.RemoveUpdates"
	MethodUpdatesRemoveCancel     = "/api/v1.0/Updates.RemoveUpdatesCancel"
	AttrUpdatesAvailableList      = "KLUpdates"
	AttrUpdateBundleDwlDate       = "KLUPDSRV_BUNDLE_DWL_DATE"
	AttrUpdateBundleID            = "KLUPDSRV_BUNDLE_ID"
	AttrUpdateBundleTypeDesc      = "KLUPDSRV_BUNDLE_TYPE_DESCR"
)

// --- Updates (4) ---

type UpdateBundleInfo struct {
	ChangeStatus    string
	CompID          string
	Component       string
	ComponentList   []string
	Date            time.Time
	HasDate         bool
	FileName        string
	Index           string
	DownloadDate    time.Time
	HasDownloadDate bool
	BundleID        string
	BundleTypeDescr string
	RelativeSrvPath string
	Size            int64
	HasSize         bool
	Type            string
}

type AvailableUpdateComponent struct {
	AppID      string
	AppSuperID string
	CompID     string
	Descr      string
	Name       string
}

func BuildGetUpdatesInfoRequest(filter []any) map[string]any {
	if filter == nil {
		filter = []any{}
	}
	return map[string]any{"pFilter": filter}
}

func BuildGetAvailableUpdatesInfoRequest(localization string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("strLocalization", localization); err != nil {
		return nil, err
	}
	return map[string]any{"strLocalization": localization}, nil
}

func BuildRemoveUpdatesCancelRequest(requestID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("strRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"strRequestId": requestID}, nil
}

func DecodeUpdatesInfo(env Envelope) ([]UpdateBundleInfo, error) {
	items, err := deliveryDecodeParamsSlice(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]UpdateBundleInfo, 0, len(items))
	for _, m := range items {
		var u UpdateBundleInfo
		if u.ChangeStatus, _, err = deliveryOptString(m["ChangeStatus"]); err != nil {
			return nil, err
		}
		if u.CompID, _, err = deliveryOptString(m["CompId"]); err != nil {
			return nil, err
		}
		if u.Component, _, err = deliveryOptString(m["Component"]); err != nil {
			return nil, err
		}
		if u.ComponentList, err = deliveryOptStringSlice(m["ComponentList"]); err != nil {
			return nil, err
		}
		if u.Date, u.HasDate, err = deliveryOptDateTime(m["Date"]); err != nil {
			return nil, err
		}
		if u.FileName, _, err = deliveryOptString(m["FileName"]); err != nil {
			return nil, err
		}
		if u.Index, _, err = deliveryOptString(m["Index"]); err != nil {
			return nil, err
		}
		if u.DownloadDate, u.HasDownloadDate, err = deliveryOptDateTime(m[AttrUpdateBundleDwlDate]); err != nil {
			return nil, err
		}
		if u.BundleID, _, err = deliveryOptString(m[AttrUpdateBundleID]); err != nil {
			return nil, err
		}
		if u.BundleTypeDescr, _, err = deliveryOptString(m[AttrUpdateBundleTypeDesc]); err != nil {
			return nil, err
		}
		if u.RelativeSrvPath, _, err = deliveryOptString(m["RelativeSrvPath"]); err != nil {
			return nil, err
		}
		if u.Size, u.HasSize, err = deliveryOptInt64(m["Size"]); err != nil {
			return nil, err
		}
		if u.Type, _, err = deliveryOptString(m["Type"]); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func DecodeAvailableUpdatesInfo(body []byte) ([]AvailableUpdateComponent, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	comps, err := deliveryDecodeParamsMap(obj["pAvailableUpdateComps"])
	if err != nil {
		return nil, err
	}
	if comps == nil {
		return nil, nil
	}
	items, err := deliveryDecodeParamsSlice(comps[AttrUpdatesAvailableList])
	if err != nil {
		return nil, err
	}
	out := make([]AvailableUpdateComponent, 0, len(items))
	for _, m := range items {
		var c AvailableUpdateComponent
		if c.AppID, _, err = deliveryOptString(m["AppId"]); err != nil {
			return nil, err
		}
		if c.AppSuperID, _, err = deliveryOptString(m["AppSuperId"]); err != nil {
			return nil, err
		}
		if c.CompID, _, err = deliveryOptString(m["CompId"]); err != nil {
			return nil, err
		}
		if c.Descr, _, err = deliveryOptString(m["Descr"]); err != nil {
			return nil, err
		}
		if c.Name, _, err = deliveryOptString(m["Name"]); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
