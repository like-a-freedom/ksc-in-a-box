package kscapi

const (
	MethodSmsSendersAllow      = "/api/v1.0/SmsSenders.AllowSenders"
	MethodSmsSendersHasAllowed = "/api/v1.0/SmsSenders.HasAllowedSenders"
)

func BuildSmsSendersAllowRequest(statuses map[string]any) (map[string]any, error) {
	if statuses == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pNewStatuses": statuses}, nil
}
