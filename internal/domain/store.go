package domain

import (
	"context"
	"time"
)

type Store interface {
	CreateWorkflow(context.Context, Workflow) (Workflow, error)
	GetWorkflow(context.Context, string) (Workflow, error)
	ListWorkflows(context.Context, int) ([]Workflow, error)
	UpdateWorkflow(context.Context, Workflow) (Workflow, error)

	CreateTask(context.Context, Task) (Task, error)
	GetTask(context.Context, string) (Task, error)
	ListTasksByWorkflow(context.Context, string) ([]Task, error)
	ListRetryScheduledTasksDue(context.Context, time.Time) ([]Task, error)
	UpdateTask(context.Context, Task) (Task, error)
	CreateTaskDependency(context.Context, TaskDependency) error
	ListDependenciesForTask(context.Context, string) ([]TaskDependency, error)

	CreateEvent(context.Context, Event) (Event, error)
	ListEventsByWorkflow(context.Context, string) ([]Event, error)
	ListEventsByTask(context.Context, string) ([]Event, error)

	CreateAgentRun(context.Context, AgentRun) (AgentRun, error)
	UpdateAgentRun(context.Context, AgentRun) (AgentRun, error)
	ListAgentRunsByTask(context.Context, string) ([]AgentRun, error)

	CreateArtifact(context.Context, StoredArtifact) (StoredArtifact, error)
	ListArtifactsByWorkflow(context.Context, string) ([]StoredArtifact, error)
	ListArtifactsByTask(context.Context, string) ([]StoredArtifact, error)
}

type Queue interface {
	PublishTask(context.Context, string) error
	ConsumeTask(context.Context) (string, error)
}
