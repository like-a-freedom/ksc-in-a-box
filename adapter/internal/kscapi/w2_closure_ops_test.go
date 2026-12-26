package kscapi

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestW2ClosureOpsDispatch(t *testing.T) {
	var calls []string
	record := func(name, body string) ktest.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, name)
			_, _ = w.Write([]byte(body))
		}
	}
	client, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			_, _ = w.Write([]byte(`{}`))
		},
		"GroupTaskControlApi.RequestStatistics":       record("GroupTaskControlApi.RequestStatistics", `{}`),
		"GroupTaskControlApi.GetTaskByRevision":       record("GroupTaskControlApi.GetTaskByRevision", `{"PxgRetVal":{"type":"params","value":{"x":1}}}`),
		"GroupTaskControlApi.RestoreTaskFromRevision": record("GroupTaskControlApi.RestoreTaskFromRevision", `{}`),
		"GroupTaskControlApi.ImportTask": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "GroupTaskControlApi.ImportTask")
			_, _ = w.Write([]byte(`{"PxgRetVal":"imp-1","pCommitInfo":{}}`))
		},
		"GroupTaskControlApi.CommitImportedTask": record("GroupTaskControlApi.CommitImportedTask", `{"PxgRetVal":"tsk-9"}`),
		"HostTasks.GetTaskData":                  record("HostTasks.GetTaskData", `{"PxgRetVal":{"type":"params","value":{}}}`),
		"HostTasks.AddTask":                      record("HostTasks.AddTask", `{"PxgRetVal":"ht-1"}`),
		"HostTasks.UpdateTask":                   record("HostTasks.UpdateTask", `{}`),
		"HostTasks.DeleteTask":                   record("HostTasks.DeleteTask", `{}`),
		"HostTasks.SetTaskStartEvent":            record("HostTasks.SetTaskStartEvent", `{}`),
		"HostTasks.GetTaskStartEvent":            record("HostTasks.GetTaskStartEvent", `{"PxgRetVal":{"type":"params","value":{"EVENT_TYPE":"ev"}}}`),
		"Tasks.GetTaskStatistics2":               record("Tasks.GetTaskStatistics2", `{"PxgRetVal":{"type":"params","value":{"GNRL_COMPLETED_PERCENT":10}}}`),
		"Tasks.GetTaskHistory": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			calls = append(calls, "Tasks.GetTaskHistory")
			_, _ = w.Write([]byte(`{"strIteratorId":"hist-iter-1"}`))
		},
		"Tasks.GetTaskData":               record("Tasks.GetTaskData", `{"PxgRetVal":{"type":"params","value":{}}}`),
		"Tasks.AddTask":                   record("Tasks.AddTask", `{"PxgRetVal":"tsk-new"}`),
		"Tasks.UpdateTask":                record("Tasks.UpdateTask", `{}`),
		"Tasks.AddHostToTask":             record("Tasks.AddHostToTask", `{}`),
		"Tasks.SetTaskStartEvent":         record("Tasks.SetTaskStartEvent", `{}`),
		"Tasks.GetTaskStartEvent":         record("Tasks.GetTaskStartEvent", `{"PxgRetVal":{"type":"params","value":{"EVENT_TYPE":"ev"}}}`),
		"Tasks.GetAllTasksOfHost":         record("Tasks.GetAllTasksOfHost", `{"PxgRetVal":["t1","t2"]}`),
		"Tasks.UpdateCredPasswords":       record("Tasks.UpdateCredPasswords", `{"PxgRetVal":"cred-req-1"}`),
		"Tasks.CancelUpdateCredPasswords": record("Tasks.CancelUpdateCredPasswords", `{}`),
	}, time.Now)
	defer func() { _ = client.Close(context.Background()) }()

	budget := &Budget{MaxRPCs: 200, MaxBytes: 4 << 20, ReserveRPCs: 4, ReserveBytes: 8192}
	ctx := context.Background()
	data := map[string]any{"x": 1}

	if err := client.RequestTaskStatistics(ctx, budget, []string{"t1"}); err != nil {
		t.Fatalf("RequestTaskStatistics: %v", err)
	}
	if _, err := client.GetTaskByRevision(ctx, budget, 5, 2); err != nil {
		t.Fatalf("GetTaskByRevision: %v", err)
	}
	if err := client.RestoreTaskFromRevision(ctx, budget, 5, 2); err != nil {
		t.Fatalf("RestoreTaskFromRevision: %v", err)
	}
	imp, err := client.ImportTask(ctx, budget, []byte("blob"), nil)
	if err != nil || imp.ImportID != "imp-1" {
		t.Fatalf("ImportTask = %+v, %v", imp, err)
	}
	if _, err := client.CommitImportedTask(ctx, budget, "imp-1", true); err != nil {
		t.Fatalf("CommitImportedTask: %v", err)
	}
	if _, err := client.GetHostTaskData(ctx, budget, "srv1", "ht1"); err != nil {
		t.Fatalf("GetHostTaskData: %v", err)
	}
	if _, err := client.AddHostTask(ctx, budget, "srv1", data); err != nil {
		t.Fatalf("AddHostTask: %v", err)
	}
	if err := client.UpdateHostTask(ctx, budget, "srv1", "ht1", data); err != nil {
		t.Fatalf("UpdateHostTask: %v", err)
	}
	if err := client.DeleteHostTask(ctx, budget, "srv1", "ht1"); err != nil {
		t.Fatalf("DeleteHostTask: %v", err)
	}
	if err := client.SetHostTaskStartEvent(ctx, budget, "srv1", "ht1", data); err != nil {
		t.Fatalf("SetHostTaskStartEvent: %v", err)
	}
	if _, err := client.GetHostTaskStartEvent(ctx, budget, "srv1", "ht1"); err != nil {
		t.Fatalf("GetHostTaskStartEvent: %v", err)
	}
	if _, err := client.GetTaskStatistics2(ctx, budget, "t1"); err != nil {
		t.Fatalf("GetTaskStatistics2: %v", err)
	}
	if _, err := client.GetTaskHistoryIterator(ctx, budget, W2TaskHistoryRequest{TaskID: "t1"}); err != nil {
		t.Fatalf("GetTaskHistoryIterator: %v", err)
	}
	if _, err := client.GetTaskData(ctx, budget, "t1"); err != nil {
		t.Fatalf("GetTaskData: %v", err)
	}
	if _, err := client.AddTask(ctx, budget, data); err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	if err := client.UpdateTask(ctx, budget, "t1", data); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if err := client.AddHostToTask(ctx, budget, "t1", "host1"); err != nil {
		t.Fatalf("AddHostToTask: %v", err)
	}
	if err := client.SetTaskStartEvent(ctx, budget, "t1", data); err != nil {
		t.Fatalf("SetTaskStartEvent: %v", err)
	}
	if _, err := client.GetTaskStartEvent(ctx, budget, "t1"); err != nil {
		t.Fatalf("GetTaskStartEvent: %v", err)
	}
	all, err := client.GetAllTasksOfHost(ctx, budget, "", "host1")
	if err != nil || len(all) != 2 {
		t.Fatalf("GetAllTasksOfHost = %v, %v", all, err)
	}
	if _, err := client.UpdateCredPasswords(ctx, budget, W2UpdateCredPasswordsRequest{User: "u", NewPassword: "n"}); err != nil {
		t.Fatalf("UpdateCredPasswords: %v", err)
	}
	if err := client.CancelUpdateCredPasswords(ctx, budget, "cred-req-1"); err != nil {
		t.Fatalf("CancelUpdateCredPasswords: %v", err)
	}
	joined := strings.Join(calls, ",")
	for _, want := range []string{
		"GroupTaskControlApi.RequestStatistics", "GroupTaskControlApi.GetTaskByRevision",
		"GroupTaskControlApi.RestoreTaskFromRevision", "GroupTaskControlApi.ImportTask",
		"GroupTaskControlApi.CommitImportedTask", "HostTasks.GetTaskData", "HostTasks.AddTask",
		"HostTasks.UpdateTask", "HostTasks.DeleteTask", "HostTasks.SetTaskStartEvent",
		"HostTasks.GetTaskStartEvent", "Tasks.GetTaskStatistics2", "Tasks.GetTaskHistory",
		"Tasks.GetTaskData", "Tasks.AddTask", "Tasks.UpdateTask", "Tasks.AddHostToTask",
		"Tasks.SetTaskStartEvent", "Tasks.GetTaskStartEvent", "Tasks.GetAllTasksOfHost",
		"Tasks.UpdateCredPasswords", "Tasks.CancelUpdateCredPasswords",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing native call %s in %s", want, joined)
		}
	}
}
