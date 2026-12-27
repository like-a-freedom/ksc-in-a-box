package kscapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// DecodeStringRetValEnvelope decodes any PxgRetVal string response
// (ResetTasksIteratorForCluster, CommitImportedTask, AddTask, ResolveTaskId, UpdateCredPasswords).
func DecodeStringRetValEnvelope(env Envelope) (string, error) {
	val, ok, _, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !ok {
		return "", ErrMalformedResponse
	}
	return val, nil
}

// DecodeNonEmptyStringRetValEnvelope decodes a required non-empty PxgRetVal string.
func DecodeNonEmptyStringRetValEnvelope(env Envelope) (string, error) {
	val, err := DecodeStringRetValEnvelope(env)
	if err != nil || val == "" {
		return "", ErrMalformedResponse
	}
	return val, nil
}

// DecodeInt64RetValEnvelope decodes a PxgRetVal integer response
// (Tasks.GetTaskGroup, Tasks.GetHostStatusRecordsCount).
func DecodeInt64RetValEnvelope(env Envelope) (int64, error) {
	val, ok, _, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return val, nil
}

// DecodeStringSliceRetValEnvelope decodes Tasks.GetAllTasksOfHost PxgRetVal array.
func DecodeStringSliceRetValEnvelope(env Envelope) ([]string, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []string
	if err := json.Unmarshal(env.PxgRetVal, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

// DecodeParamsRetValEnvelope decodes generic task params objects
// (GetTaskData, GetTaskByRevision, HostTasks.GetTaskData).
func DecodeParamsRetValEnvelope(env Envelope) (map[string]jsontext.Value, error) {
	return taskDecodeObject(env.PxgRetVal)
}
