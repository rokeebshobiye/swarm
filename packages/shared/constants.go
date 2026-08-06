package shared

const (
	TaskStatusCreated        = "created"
	TaskStatusQueued         = "queued"
	TaskStatusLeased         = "leased"
	TaskStatusRunning        = "running"
	TaskStatusSucceeded      = "succeeded"
	TaskStatusFailed         = "failed"
	TaskStatusRetryScheduled = "retry_scheduled"
	TaskStatusCancelled      = "cancelled"
	TaskStatusDeadLettered   = "dead_lettered"

	WorkflowStatusCreated   = "created"
	WorkflowStatusRunning   = "running"
	WorkflowStatusSucceeded = "succeeded"
	WorkflowStatusFailed    = "failed"
)
