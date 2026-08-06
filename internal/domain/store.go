package domain

import "context"

type Store interface {
	CreateWorkflow(context.Context, Workflow) (Workflow, error)
	GetWorkflow(context.Context, string) (Workflow, error)
	UpdateWorkflow(context.Context, Workflow) (Workflow, error)

	CreateTask(context.Context, Task) (Task, error)
	GetTask(context.Context, string) (Task, error)
	ListTasksByWorkflow(context.Context, string) ([]Task, error)
	UpdateTask(context.Context, Task) (Task, error)
	CreateTaskDependency(context.Context, TaskDependency) error
	ListDependenciesForTask(context.Context, string) ([]TaskDependency, error)

	CreateEvent(context.Context, Event) (Event, error)
	ListEventsByWorkflow(context.Context, string) ([]Event, error)
	ListEventsByTask(context.Context, string) ([]Event, error)
}

type Queue interface {
	PublishTask(context.Context, string) error
	ConsumeTask(context.Context) (string, error)
}
