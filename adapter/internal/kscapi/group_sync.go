package kscapi

import (
	jsontext "encoding/json/jsontext"
	"fmt"
	"strings"
)

const (
	MethodGroupSyncGetInfo          = "/api/v1.0/GroupSync.GetSyncInfo"
	MethodGroupSyncGetHostsInfo     = "/api/v1.0/GroupSync.GetSyncHostsInfo"
	MethodGroupSyncGetDeliveryTime  = "/api/v1.0/GroupSync.GetSyncDeliveryTime"
	MethodGroupSyncIterGetNextItems = "/api/v1.0/GroupSyncIterator.GetNextItems"
	MethodGroupSyncIterRelease      = "/api/v1.0/GroupSyncIterator.ReleaseIterator"
)

// GroupSyncPage represents GroupSyncIterator.GetNextItems output.
type GroupSyncPage struct {
	Count int64
	EOF   bool
	Data  jsontext.Value
}

func BuildGroupSyncIterGetNext(iterator string, count int) (map[string]any, error) {
	if strings.TrimSpace(iterator) == "" {
		return nil, fmt.Errorf("%w: szwIterator is required", errInvalidArg)
	}
	if count <= 0 {
		return nil, fmt.Errorf("%w: nCount must be positive", errInvalidArg)
	}
	return map[string]any{"szwIterator": iterator, "nCount": count}, nil
}

func BuildGroupSyncIterRelease(iterator string) (map[string]any, error) {
	if strings.TrimSpace(iterator) == "" {
		return nil, fmt.Errorf("%w: szwIterator is required", errInvalidArg)
	}
	return map[string]any{"szwIterator": iterator}, nil
}

func DecodeGroupSyncPage(body []byte) (GroupSyncPage, error) {
	var wire struct {
		Count int64          `json:"PxgRetVal"`
		EOF   bool           `json:"bEOF"`
		Data  jsontext.Value `json:"pData"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return GroupSyncPage{}, err
	}
	return GroupSyncPage{Count: wire.Count, EOF: wire.EOF, Data: wire.Data}, nil
}

func BuildGetSyncDeliveryTime(syncID int, hostID string) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", errInvalidArg)
	}
	if strings.TrimSpace(hostID) == "" {
		return nil, fmt.Errorf("%w: szwHostId is required", errInvalidArg)
	}
	return map[string]any{"nSync": syncID, "szwHostId": hostID}, nil
}

func BuildGetSyncHostsInfo(syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", errInvalidArg)
	}
	if err := accessValidateNonEmptyFields("arrFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	return map[string]any{
		"nSync":             syncID,
		"arrFieldsToReturn": accessCopyStrings(fieldsToReturn),
		"arrFieldsToOrder":  accessCopyStrings(fieldsToOrder),
		"nLifeTime":         lifeTime,
	}, nil
}

func BuildGetSyncInfo(syncID int, fields []string) (map[string]any, error) {
	if syncID <= 0 {
		return nil, fmt.Errorf("%w: nSync must be positive", errInvalidArg)
	}
	if err := accessValidateNonEmptyFields("arrFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nSync":             syncID,
		"arrFieldsToReturn": accessCopyStrings(fields),
	}, nil
}
