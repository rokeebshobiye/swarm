package agentsdk

import "time"

// Task is the structured work envelope consumed by an agent.
type Task struct {
	ID           string         `json:"id"`
	WorkflowID   string         `json:"workflow_id"`
	ProjectID    string         `json:"project_id"`
	RepositoryID string         `json:"repository_id,omitempty"`
	Agent        string         `json:"agent"`
	Type         string         `json:"type"`
	Title        string         `json:"title,omitempty"`
	Status       string         `json:"status"`
	Priority     string         `json:"priority"`
	Permissions  []string       `json:"permissions,omitempty"`
	AllowedTools []string       `json:"allowed_tools,omitempty"`
	Input        map[string]any `json:"input"`
	Output       map[string]any `json:"output,omitempty"`
	Error        map[string]any `json:"error,omitempty"`
	AttemptCount int            `json:"attempt_count"`
	MaxAttempts  int            `json:"max_attempts"`
	RetryAfter   *time.Time     `json:"retry_after,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// Result is the structured output returned by an agent.
type Result struct {
	TaskID    string         `json:"task_id"`
	Agent     string         `json:"agent"`
	Status    string         `json:"status"`
	Summary   string         `json:"summary"`
	Outputs   map[string]any `json:"outputs,omitempty"`
	Artifacts []Artifact     `json:"artifacts,omitempty"`
}

// Artifact captures a durable output produced during a task.
type Artifact struct {
	Type string         `json:"type"`
	Name string         `json:"name"`
	URI  string         `json:"uri"`
	Data map[string]any `json:"data,omitempty"`
}
