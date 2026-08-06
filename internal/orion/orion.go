package orion

import (
	"context"
	"time"

	"swarm/internal/domain"
	"swarm/internal/platform/id"
	"swarm/packages/shared"
)

type Service struct {
	store domain.Store
	queue domain.Queue
}

func NewService(store domain.Store, queue domain.Queue) *Service {
	return &Service{store: store, queue: queue}
}

type GitHubIssueEvent struct {
	ProjectID    string `json:"project_id"`
	RepositoryID string `json:"repository_id,omitempty"`
	IssueNumber  int    `json:"issue_number"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	URL          string `json:"url,omitempty"`
}

type IntakeResult struct {
	Workflow domain.Workflow `json:"workflow"`
	Task     domain.Task     `json:"task"`
}

func (s *Service) HandleGitHubIssueOpened(ctx context.Context, event GitHubIssueEvent) (IntakeResult, error) {
	now := time.Now().UTC()
	projectID := event.ProjectID
	if projectID == "" {
		projectID = "default"
	}

	workflow := domain.Workflow{
		ID:           id.New("wf"),
		ProjectID:    projectID,
		RepositoryID: event.RepositoryID,
		Type:         "github.issue_implementation",
		Status:       shared.WorkflowStatusRunning,
		CurrentState: "architecture_analysis",
		SourceEvent: map[string]any{
			"type":         "github.issue.opened",
			"issue_number": event.IssueNumber,
			"title":        event.Title,
			"url":          event.URL,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	workflow, err := s.store.CreateWorkflow(ctx, workflow)
	if err != nil {
		return IntakeResult{}, err
	}

	task := domain.Task{
		ID:           id.New("task"),
		WorkflowID:   workflow.ID,
		ProjectID:    workflow.ProjectID,
		RepositoryID: workflow.RepositoryID,
		Agent:        string(shared.AgentAtlas),
		Type:         "architecture.analysis",
		Status:       shared.TaskStatusQueued,
		Priority:     "normal",
		Input: map[string]any{
			"requirement":  event.Title + "\n\n" + event.Body,
			"issue_number": event.IssueNumber,
			"issue_url":    event.URL,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	task, err = s.store.CreateTask(ctx, task)
	if err != nil {
		return IntakeResult{}, err
	}

	if err := s.queue.PublishTask(ctx, task.ID); err != nil {
		return IntakeResult{}, err
	}

	return IntakeResult{Workflow: workflow, Task: task}, nil
}
