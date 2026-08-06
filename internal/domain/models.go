package domain

import (
	"time"

	"swarm/packages/agent-sdk"
)

type Workflow struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"project_id"`
	RepositoryID string         `json:"repository_id,omitempty"`
	Type         string         `json:"type"`
	Status       string         `json:"status"`
	CurrentState string         `json:"current_state"`
	SourceEvent  map[string]any `json:"source_event,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type TaskDependency struct {
	TaskID          string `json:"task_id"`
	DependsOnTaskID string `json:"depends_on_task_id"`
}

type Event struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"project_id,omitempty"`
	RepositoryID string         `json:"repository_id,omitempty"`
	WorkflowID   string         `json:"workflow_id,omitempty"`
	TaskID       string         `json:"task_id,omitempty"`
	Type         string         `json:"type"`
	Source       string         `json:"source"`
	Payload      map[string]any `json:"payload"`
	OccurredAt   time.Time      `json:"occurred_at"`
}

type Task = agentsdk.Task
type Result = agentsdk.Result
type Artifact = agentsdk.Artifact
