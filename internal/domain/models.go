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

type AgentRun struct {
	ID               string         `json:"id"`
	TaskID           string         `json:"task_id"`
	AgentName        string         `json:"agent_name"`
	Status           string         `json:"status"`
	StartedAt        time.Time      `json:"started_at"`
	CompletedAt      *time.Time     `json:"completed_at,omitempty"`
	LLMProvider      string         `json:"llm_provider,omitempty"`
	LLMModel         string         `json:"llm_model,omitempty"`
	PromptTokens     int            `json:"prompt_tokens,omitempty"`
	CompletionTokens int            `json:"completion_tokens,omitempty"`
	CostUSD          float64        `json:"cost_usd,omitempty"`
	Error            map[string]any `json:"error,omitempty"`
}

type StoredArtifact struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"project_id"`
	RepositoryID string         `json:"repository_id,omitempty"`
	WorkflowID   string         `json:"workflow_id,omitempty"`
	TaskID       string         `json:"task_id,omitempty"`
	Type         string         `json:"type"`
	Name         string         `json:"name"`
	URI          string         `json:"uri"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}

type Task = agentsdk.Task
type Result = agentsdk.Result
type Artifact = agentsdk.Artifact
