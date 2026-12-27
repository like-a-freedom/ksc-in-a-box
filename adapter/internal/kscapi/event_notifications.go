package kscapi

import jsontext "encoding/json/jsontext"

const (
	MethodEventNotifGetDefaultSettings    = "/api/v1.0/EventNotificationProperties.GetDefaultSettings"
	MethodEventNotifSetDefaultSettings    = "/api/v1.0/EventNotificationProperties.SetDefaultSettings"
	MethodEventNotifTestNotification      = "/api/v1.0/EventNotificationProperties.TestNotification"
	MethodEventNotifGetNotificationLimits = "/api/v1.0/EventNotificationProperties.GetNotificationLimits"
	MethodEventNotifSetNotificationLimits = "/api/v1.0/EventNotificationProperties.SetNotificationLimits"
	AttrNotifEventTypeLive                = "KLEVP_ND_EVETN_TYPE"
	AttrNotifMaxEventsPerPeriod           = "KLEVP_MAX_EVENTS_TO_SEND_PER_PERIOD"
	AttrNotifTestPeriod                   = "KLEVP_TEST_PERIOD_TO_SEND_EVENTS"
)

// NotificationSettings wraps EventNotificationProperties.GetDefaultSettings.
// Raw settings may carry SMTP or SMS gateway credentials and are redacted on format.
type NotificationSettings struct {
	Raw map[string]jsontext.Value `json:"-"`
}

func (NotificationSettings) String() string { return "kscapi.NotificationSettings{[REDACTED]}" }

// NotificationLimits holds EventNotificationProperties.GetNotificationLimits values.
type NotificationLimits struct {
	MaxEventsPerPeriod int64
	TestPeriod         int64
}

func BuildEventNotificationSetSettingsRequest(settings map[string]any) (map[string]any, error) {
	if settings == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pSettings": settings}, nil
}

func BuildEventNotificationTestRequest(notifType int, settings map[string]any) (map[string]any, error) {
	if settings == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"eType": notifType, "pSettings": settings}, nil
}

func DecodeNotificationSettingsEnvelope(env Envelope) (NotificationSettings, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return NotificationSettings{}, err
	}
	return NotificationSettings{Raw: m}, nil
}

func DecodeNotificationLimitsEnvelope(env Envelope) (NotificationLimits, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return NotificationLimits{}, err
	}
	maxEvents, err := eventOptInt64(m[AttrNotifMaxEventsPerPeriod])
	if err != nil || maxEvents == nil {
		return NotificationLimits{}, ErrMalformedResponse
	}
	period, err := eventOptInt64(m[AttrNotifTestPeriod])
	if err != nil || period == nil {
		return NotificationLimits{}, ErrMalformedResponse
	}
	return NotificationLimits{MaxEventsPerPeriod: *maxEvents, TestPeriod: *period}, nil
}

func (s NotificationSettings) GoString() string { return s.String() }
