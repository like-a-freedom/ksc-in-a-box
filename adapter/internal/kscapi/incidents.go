package kscapi

import "strings"

// IncidentSearchResult holds HostGroup.FindIncidents output.
type IncidentSearchResult struct {
	Count    int64
	Accessor string
}

// BuildFindIncidentsRequest constructs HostGroup.FindIncidents.
// Uses pFieldsToReturn / pFieldsToOrder (not vecFieldsToReturn).
func BuildFindIncidentsRequest(filter string, fields []string, order []EventOrderField, lifetimeSec int) (map[string]any, error) {
	if len(fields) == 0 || !eventValidLifetime(lifetimeSec) {
		return nil, ErrInvalidTransportCfg
	}
	outFields := make([]string, len(fields))
	for i, f := range fields {
		if strings.TrimSpace(f) == "" {
			return nil, ErrInvalidTransportCfg
		}
		outFields[i] = f
	}
	return map[string]any{
		"strFilter":       filter,
		"pFieldsToReturn": outFields,
		"pFieldsToOrder":  eventEncodeOrderFields(order),
		"lMaxLifeTime":    lifetimeSec,
	}, nil
}

func BuildAddIncidentRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pData": data}, nil
}

func BuildUpdateIncidentRequest(id int, data map[string]any) (map[string]any, error) {
	if id <= 0 || len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id, "pData": data}, nil
}

func BuildDeleteIncidentRequest(id int) (map[string]any, error) {
	if id <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id}, nil
}

func DecodeFindIncidentsResponse(body []byte) (IncidentSearchResult, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return IncidentSearchResult{}, err
	}
	cnt, err := eventOptInt64(m["PxgRetVal"])
	if err != nil || cnt == nil || *cnt < 0 {
		return IncidentSearchResult{}, ErrMalformedResponse
	}
	acc, err := eventReqNonEmptyString(m, "strAccessor")
	if err != nil {
		return IncidentSearchResult{}, err
	}
	return IncidentSearchResult{Count: *cnt, Accessor: acc}, nil
}
