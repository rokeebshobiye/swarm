package domain

const (
	EventWorkflowCreated   = "workflow.created"
	EventWorkflowSucceeded = "workflow.succeeded"
	EventWorkflowFailed    = "workflow.failed"

	EventTaskCreated   = "task.created"
	EventTaskQueued    = "task.queued"
	EventTaskStarted   = "task.started"
	EventTaskSucceeded = "task.succeeded"
	EventTaskFailed    = "task.failed"
)
