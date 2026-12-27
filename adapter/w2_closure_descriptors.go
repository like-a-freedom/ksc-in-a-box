package kscapiadapter

// W2 closure canonical dotted Operation IDs.
const (
	OpRequestTaskStatistics   Operation = "tasks.statistics.request"
	OpGetTaskByRevision       Operation = "tasks.revision.get"
	OpRestoreTaskFromRevision Operation = "tasks.revision.restore"
	OpImportTask              Operation = "tasks.import"
	OpCommitImportedTask      Operation = "tasks.import.commit"
	OpGetHostTaskData         Operation = "host_tasks.data.get"
	OpCreateHostTask          Operation = "host_tasks.create"
	OpUpdateHostTask          Operation = "host_tasks.update"
	OpDeleteHostTask          Operation = "host_tasks.delete"
	OpSetHostTaskStartEvent   Operation = "host_tasks.start_event.set"
	OpGetHostTaskStartEvent   Operation = "host_tasks.start_event.get"
	OpGetTaskStats2           Operation = "tasks.stats2.get"
	OpGetTaskHistory          Operation = "tasks.history.get"
	OpGetTaskData             Operation = "tasks.data.get"
	OpCreateTask              Operation = "tasks.create"
	OpUpdateTask              Operation = "tasks.update"
	OpAddHostToTask           Operation = "tasks.hosts.add"
	OpSetTaskStartEvent       Operation = "tasks.start_event.set"
	OpGetTaskStartEvent       Operation = "tasks.start_event.get"
	OpListDeviceTasks         Operation = "devices.tasks.list"
	OpResolveTaskID           Operation = "tasks.resolve"
	OpUpdateCredPasswords     Operation = "tasks.credentials.update"
	OpCancelCredUpdate        Operation = "tasks.credentials.cancel"
)

// TaskClosureDescriptors returns descriptors for W2 closure methods.
func TaskClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		execDesc(OpRequestTaskStatistics, "requestTaskStatistics", DurationBounded, "GroupTaskControlApi.RequestStatistics"),
		readDesc(OpGetTaskByRevision, "getTaskByRevision", "GroupTaskControlApi.GetTaskByRevision"),
		withPrecondition(updateDesc(OpRestoreTaskFromRevision, "restoreTaskFromRevision", BlastRadiusTarget, "GroupTaskControlApi.RestoreTaskFromRevision"), PreconditionFingerprint),
		updateDesc(OpImportTask, "importTask", BlastRadiusTarget, "GroupTaskControlApi.ImportTask"),
		updateDesc(OpCommitImportedTask, "commitImportedTask", BlastRadiusTarget, "GroupTaskControlApi.CommitImportedTask"),
		readDesc(OpGetHostTaskData, "getHostTaskData", "HostTasks.GetTaskData"),
		updateDesc(OpCreateHostTask, "createHostTask", BlastRadiusTarget, "HostTasks.AddTask"),
		withPrecondition(updateDesc(OpUpdateHostTask, "updateHostTask", BlastRadiusTarget, "HostTasks.UpdateTask"), PreconditionFingerprint),
		deleteDesc(OpDeleteHostTask, "deleteHostTask", EvidenceDocumented, "HostTasks.DeleteTask"),
		updateDesc(OpSetHostTaskStartEvent, "setHostTaskStartEvent", BlastRadiusTarget, "HostTasks.SetTaskStartEvent"),
		readDesc(OpGetHostTaskStartEvent, "getHostTaskStartEvent", "HostTasks.GetTaskStartEvent"),
		readDesc(OpGetTaskStats2, "getTaskStats2", "Tasks.GetTaskStatistics2"),
		readDesc(OpGetTaskHistory, "getTaskHistory", "Tasks.GetTaskHistory"),
		readDesc(OpGetTaskData, "getTaskData", "Tasks.GetTaskData"),
		updateDesc(OpCreateTask, "createTask", BlastRadiusTarget, "Tasks.AddTask"),
		withPrecondition(updateDesc(OpUpdateTask, "updateTask", BlastRadiusTarget, "Tasks.UpdateTask"), PreconditionFingerprint),
		updateDesc(OpAddHostToTask, "addHostToTask", BlastRadiusTarget, "Tasks.AddHostToTask"),
		updateDesc(OpSetTaskStartEvent, "setTaskStartEvent", BlastRadiusTarget, "Tasks.SetTaskStartEvent"),
		readDesc(OpGetTaskStartEvent, "getTaskStartEvent", "Tasks.GetTaskStartEvent"),
		readDesc(OpListDeviceTasks, "listDeviceTasks", "Tasks.GetAllTasksOfHost"),
		readDesc(OpResolveTaskID, "resolveTaskId", "Tasks.ResolveTaskId"),
		execDesc(OpUpdateCredPasswords, "updateTaskCredPasswords", DurationBounded, "Tasks.UpdateCredPasswords"),
		execDesc(OpCancelCredUpdate, "cancelTaskCredUpdate", DurationBounded, "Tasks.CancelUpdateCredPasswords"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
