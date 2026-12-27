package kscapi

import (
	jsontext "encoding/json/jsontext"
	"strings"
)

const (
	MethodConEventsSubscribe                 = "/api/v1.0/ConEvents.Subscribe"
	MethodConEventsUnSubscribe               = "/api/v1.0/ConEvents.UnSubscribe"
	MethodConEventsRetrieve                  = "/api/v1.0/ConEvents.Retrieve"
	MethodConEventsIsServiceConsoleAvailable = "/api/v1.0/ConEvents.IsServiceConsoleAvailable"
	MethodConEventsIsAnyServiceConsoleAvail  = "/api/v1.0/ConEvents.IsAnyServiceConsoleAvailable"
)

// ConEventSubscription is the result of ConEvents.Subscribe.
type ConEventSubscription struct {
	SubscriptionID int
	PeriodMillis   int
}

// ConEventBatch is the result of ConEvents.Retrieve.
type ConEventBatch struct {
	HasMore      bool
	PeriodMillis int
	Events       []map[string]jsontext.Value
}

func BuildConEventsSubscribeRequest(eventName string, filter map[string]any) (map[string]any, error) {
	if strings.TrimSpace(eventName) == "" {
		return nil, ErrInvalidTransportCfg
	}
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{"wstrEvent": eventName, "pFilter": filter}, nil
}

func BuildConEventsUnSubscribeRequest(subscriptionID int) (map[string]any, error) {
	if subscriptionID <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nSubsId": subscriptionID}, nil
}

func BuildConEventsIsServiceConsoleAvailableRequest(prodName, prodVersion string) (map[string]any, error) {
	if strings.TrimSpace(prodName) == "" || strings.TrimSpace(prodVersion) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"wstrProdName": prodName, "wstrProdVersion": prodVersion}, nil
}

func DecodeConEventsSubscribeResponse(body []byte) (ConEventSubscription, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return ConEventSubscription{}, err
	}
	id, err := eventReqInt(m, "PxgRetVal")
	if err != nil {
		return ConEventSubscription{}, err
	}
	period, err := eventReqInt(m, "nPeriod")
	if err != nil {
		return ConEventSubscription{}, err
	}
	return ConEventSubscription{SubscriptionID: id, PeriodMillis: period}, nil
}

func DecodeConEventsRetrieveResponse(body []byte) (ConEventBatch, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return ConEventBatch{}, err
	}
	hasMore, err := eventReqBool(m, "PxgRetVal")
	if err != nil {
		return ConEventBatch{}, err
	}
	period, err := eventReqInt(m, "nPeriod")
	if err != nil {
		return ConEventBatch{}, err
	}
	rawEvents, ok := m["pEvents"]
	if !ok || rawEvents.Kind() != '[' {
		return ConEventBatch{}, ErrMalformedResponse
	}
	events, err := eventDecodeParamsArray(rawEvents)
	if err != nil {
		return ConEventBatch{}, err
	}
	return ConEventBatch{HasMore: hasMore, PeriodMillis: period, Events: events}, nil
}
