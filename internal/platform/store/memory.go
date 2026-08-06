package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"swarm/internal/domain"
	"swarm/packages/shared"
)

var ErrNotFound = errors.New("not found")

type MemoryStore struct {
	mu        sync.RWMutex
	workflows map[string]domain.Workflow
	tasks     map[string]domain.Task
	deps      []domain.TaskDependency
	events    []domain.Event
	runs      map[string]domain.AgentRun
	artifacts []domain.StoredArtifact
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		workflows: map[string]domain.Workflow{},
		tasks:     map[string]domain.Task{},
		deps:      []domain.TaskDependency{},
		events:    []domain.Event{},
		runs:      map[string]domain.AgentRun{},
		artifacts: []domain.StoredArtifact{},
	}
}

func (s *MemoryStore) CreateWorkflow(_ context.Context, workflow domain.Workflow) (domain.Workflow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workflows[workflow.ID] = workflow
	return workflow, nil
}

func (s *MemoryStore) GetWorkflow(_ context.Context, id string) (domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	workflow, ok := s.workflows[id]
	if !ok {
		return domain.Workflow{}, ErrNotFound
	}
	return workflow, nil
}

func (s *MemoryStore) ListWorkflows(_ context.Context, limit int) ([]domain.Workflow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	workflows := make([]domain.Workflow, 0, len(s.workflows))
	for _, workflow := range s.workflows {
		workflows = append(workflows, workflow)
	}
	sort.Slice(workflows, func(i, j int) bool {
		return workflows[i].UpdatedAt.After(workflows[j].UpdatedAt)
	})
	if limit > 0 && len(workflows) > limit {
		workflows = workflows[:limit]
	}
	return workflows, nil
}

func (s *MemoryStore) UpdateWorkflow(_ context.Context, workflow domain.Workflow) (domain.Workflow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.workflows[workflow.ID]; !ok {
		return domain.Workflow{}, ErrNotFound
	}
	s.workflows[workflow.ID] = workflow
	return workflow, nil
}

func (s *MemoryStore) CreateTask(_ context.Context, task domain.Task) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ID] = task
	return task, nil
}

func (s *MemoryStore) GetTask(_ context.Context, id string) (domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[id]
	if !ok {
		return domain.Task{}, ErrNotFound
	}
	return task, nil
}

func (s *MemoryStore) ListTasksByWorkflow(_ context.Context, workflowID string) ([]domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]domain.Task, 0)
	for _, task := range s.tasks {
		if task.WorkflowID == workflowID {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (s *MemoryStore) ListRetryScheduledTasksDue(_ context.Context, dueAt time.Time) ([]domain.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]domain.Task, 0)
	for _, task := range s.tasks {
		if task.Status != shared.TaskStatusRetryScheduled || task.RetryAfter == nil {
			continue
		}
		if task.RetryAfter.After(dueAt) {
			continue
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (s *MemoryStore) UpdateTask(_ context.Context, task domain.Task) (domain.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[task.ID]; !ok {
		return domain.Task{}, ErrNotFound
	}
	s.tasks[task.ID] = task
	return task, nil
}

func (s *MemoryStore) CreateTaskDependency(_ context.Context, dependency domain.TaskDependency) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deps = append(s.deps, dependency)
	return nil
}

func (s *MemoryStore) ListDependenciesForTask(_ context.Context, taskID string) ([]domain.TaskDependency, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dependencies := make([]domain.TaskDependency, 0)
	for _, dependency := range s.deps {
		if dependency.TaskID == taskID {
			dependencies = append(dependencies, dependency)
		}
	}
	return dependencies, nil
}

func (s *MemoryStore) CreateEvent(_ context.Context, event domain.Event) (domain.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return event, nil
}

func (s *MemoryStore) ListEventsByWorkflow(_ context.Context, workflowID string) ([]domain.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	events := make([]domain.Event, 0)
	for _, event := range s.events {
		if event.WorkflowID == workflowID {
			events = append(events, event)
		}
	}
	return events, nil
}

func (s *MemoryStore) ListEventsByTask(_ context.Context, taskID string) ([]domain.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	events := make([]domain.Event, 0)
	for _, event := range s.events {
		if event.TaskID == taskID {
			events = append(events, event)
		}
	}
	return events, nil
}

func (s *MemoryStore) CreateAgentRun(_ context.Context, run domain.AgentRun) (domain.AgentRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[run.ID] = run
	return run, nil
}

func (s *MemoryStore) UpdateAgentRun(_ context.Context, run domain.AgentRun) (domain.AgentRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.runs[run.ID]; !ok {
		return domain.AgentRun{}, ErrNotFound
	}
	s.runs[run.ID] = run
	return run, nil
}

func (s *MemoryStore) ListAgentRunsByTask(_ context.Context, taskID string) ([]domain.AgentRun, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	runs := make([]domain.AgentRun, 0)
	for _, run := range s.runs {
		if run.TaskID == taskID {
			runs = append(runs, run)
		}
	}
	return runs, nil
}

func (s *MemoryStore) CreateArtifact(_ context.Context, artifact domain.StoredArtifact) (domain.StoredArtifact, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.artifacts = append(s.artifacts, artifact)
	return artifact, nil
}

func (s *MemoryStore) ListArtifactsByWorkflow(_ context.Context, workflowID string) ([]domain.StoredArtifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	artifacts := make([]domain.StoredArtifact, 0)
	for _, artifact := range s.artifacts {
		if artifact.WorkflowID == workflowID {
			artifacts = append(artifacts, artifact)
		}
	}
	return artifacts, nil
}

func (s *MemoryStore) ListArtifactsByTask(_ context.Context, taskID string) ([]domain.StoredArtifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	artifacts := make([]domain.StoredArtifact, 0)
	for _, artifact := range s.artifacts {
		if artifact.TaskID == taskID {
			artifacts = append(artifacts, artifact)
		}
	}
	return artifacts, nil
}
