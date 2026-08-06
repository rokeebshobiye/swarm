package shared

// AgentID uniquely identifies an agent.
type AgentID string

// TaskID uniquely identifies a task.
type TaskID string

// WorkflowID uniquely identifies a workflow.
type WorkflowID string

// ProjectID uniquely identifies a project.
type ProjectID string

// RepositoryID uniquely identifies a repository.
type RepositoryID string

const (
	AgentOrion    AgentID = "orion"
	AgentAtlas    AgentID = "atlas"
	AgentNova     AgentID = "nova"
	AgentLuna     AgentID = "luna"
	AgentSentinel AgentID = "sentinel"
	AgentForge    AgentID = "forge"
	AgentHermes   AgentID = "hermes"
)
