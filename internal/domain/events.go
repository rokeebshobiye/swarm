package domain

const (
	EventWorkflowCreated   = "workflow.created"
	EventWorkflowSucceeded = "workflow.succeeded"
	EventWorkflowFailed    = "workflow.failed"

	EventTaskCreated        = "task.created"
	EventTaskQueued         = "task.queued"
	EventTaskStarted        = "task.started"
	EventTaskSucceeded      = "task.succeeded"
	EventTaskFailed         = "task.failed"
	EventTaskRetryScheduled = "task.retry_scheduled"
	EventTaskDeadLettered   = "task.dead_lettered"
)
