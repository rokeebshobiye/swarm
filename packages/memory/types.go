package memory

import "time"

type Scope string

const (
	ScopeGlobal     Scope = "global"
	ScopeProject    Scope = "project"
	ScopeRepository Scope = "repository"
	ScopeWorkflow   Scope = "workflow"
	ScopeAgent      Scope = "agent"
)

type Type string

const (
	TypeArchitectureDecision Type = "architecture_decision"
	TypeRepositorySummary    Type = "repository_summary"
	TypeCodingConvention     Type = "coding_convention"
	TypeIncidentSummary      Type = "incident_summary"
	TypeTaskSummary          Type = "task_summary"
	TypeReviewFinding        Type = "review_finding"
	TypeDeploymentNote       Type = "deployment_note"
)

type Record struct {
	ID           string         `json:"id"`
	ProjectID    string         `json:"project_id"`
	RepositoryID string         `json:"repository_id,omitempty"`
	WorkflowID   string         `json:"workflow_id,omitempty"`
	Agent        string         `json:"agent,omitempty"`
	Scope        Scope          `json:"scope"`
	Type         Type           `json:"type"`
	Content      string         `json:"content"`
	Metadata     map[string]any `json:"metadata,omitempty"`
	Embedding    []float32      `json:"embedding,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type PutRequest struct {
	ProjectID    string         `json:"project_id"`
	RepositoryID string         `json:"repository_id,omitempty"`
	WorkflowID   string         `json:"workflow_id,omitempty"`
	Agent        string         `json:"agent,omitempty"`
	Scope        Scope          `json:"scope"`
	Type         Type           `json:"type"`
	Content      string         `json:"content"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type SearchRequest struct {
	ProjectID      string    `json:"project_id"`
	RepositoryID   string    `json:"repository_id,omitempty"`
	Scope          Scope     `json:"scope,omitempty"`
	Query          string    `json:"query"`
	QueryEmbedding []float32 `json:"query_embedding,omitempty"`
	Limit          int       `json:"limit,omitempty"`
}

type SearchResult struct {
	Record Record  `json:"record"`
	Score  float64 `json:"score"`
}
