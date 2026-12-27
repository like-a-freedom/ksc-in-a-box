package kscapi

import jsontext "encoding/json/jsontext"

const (
	MethodSpamEventsGetList         = "/api/v1.0/SpamEvents.GetSpamList"
	MethodSpamEventsRemove          = "/api/v1.0/SpamEvents.RemoveFromSpamList"
	MethodSpamEventsAddExclusion    = "/api/v1.0/SpamEvents.AddToExclusion"
	MethodSpamEventsRemoveExclusion = "/api/v1.0/SpamEvents.RemoveFromExclusion"
	MethodHostGroupFindIncidents    = "/api/v1.0/HostGroup.FindIncidents"
	MethodHostGroupAddIncident      = "/api/v1.0/HostGroup.AddIncident"
	MethodHostGroupUpdateIncident   = "/api/v1.0/HostGroup.UpdateIncident"
	MethodHostGroupDeleteIncident   = "/api/v1.0/HostGroup.DeleteIncident"
)

func BuildSpamEventIDsRequest(ids []int64) (map[string]any, error) {
	if len(ids) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	cp := make([]int64, len(ids))
	copy(cp, ids)
	return map[string]any{"pArraySpamEventIds": cp}, nil
}

func DecodeSpamListEnvelope(env Envelope) ([]map[string]jsontext.Value, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	return eventDecodeParamsArray(env.PxgRetVal)
}
