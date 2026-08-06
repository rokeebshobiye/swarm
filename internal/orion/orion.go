package orion

import (
	"context"
	"time"

	"swarm/internal/domain"
	"swarm/internal/permissions"
	"swarm/internal/platform/id"
	"swarm/internal/tools"
	"swarm/packages/shared"
)

type Service struct {
	store  domain.Store
	queue  domain.Queue
	policy permissions.Policy
}

func NewService(store domain.Store, queue domain.Queue) *Service {
	return &Service{store: store, queue: queue, policy: permissions.DefaultPolicy()}
}

type GitHubIssueEvent struct {
	ProjectID          string `json:"project_id"`
	RepositoryID       string `json:"repository_id,omitempty"`
	Repository         string `json:"repository,omitempty"`
	RepositoryFullName string `json:"repository_full_name,omitempty"`
	GitHubOwner        string `json:"github_owner,omitempty"`
	GitHubRepository   string `json:"github_repository,omitempty"`
	Branch             string `json:"branch,omitempty"`
	BaseRef            string `json:"base_ref,omitempty"`
	TargetFile         string `json:"target_file,omitempty"`
	Content            string `json:"content,omitempty"`
	DocsFile           string `json:"docs_file,omitempty"`
	DocsContent        string `json:"docs_content,omitempty"`
	UIFile             string `json:"ui_file,omitempty"`
	UIContent          string `json:"ui_content,omitempty"`
	DeliveryID         string `json:"delivery_id,omitempty"`
	IssueNumber        int    `json:"issue_number"`
	Title              string `json:"title"`
	Body               string `json:"body"`
	URL                string `json:"url,omitempty"`
}

type IntakeResult struct {
	Workflow domain.Workflow `json:"workflow"`
	Tasks    []domain.Task   `json:"tasks"`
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
	if event.DeliveryID != "" {
		workflow.SourceEvent["delivery_id"] = event.DeliveryID
	}

	workflow, err := s.store.CreateWorkflow(ctx, workflow)
	if err != nil {
		return IntakeResult{}, err
	}
	if _, err := s.store.CreateEvent(ctx, domain.NewEvent(domain.EventWorkflowCreated, "orion", workflow, "", map[string]any{
		"workflow_type": workflow.Type,
		"state":         workflow.CurrentState,
	})); err != nil {
		return IntakeResult{}, err
	}

	commonInput := map[string]any{
		"requirement":  event.Title + "\n\n" + event.Body,
		"issue_number": event.IssueNumber,
		"issue_url":    event.URL,
	}
	if event.Repository != "" {
		commonInput["repository"] = event.Repository
		commonInput["workspace_id"] = workflow.ID
		commonInput["base_ref"] = "origin/HEAD"
		if event.BaseRef != "" {
			commonInput["base_ref"] = event.BaseRef
		}
	}
	if event.RepositoryFullName != "" {
		commonInput["repository_full_name"] = event.RepositoryFullName
	}
	if event.GitHubOwner != "" {
		commonInput["github_owner"] = event.GitHubOwner
	}
	if event.GitHubRepository != "" {
		commonInput["github_repository"] = event.GitHubRepository
	}
	if event.Branch != "" {
		commonInput["branch"] = event.Branch
	}
	if event.TargetFile != "" {
		commonInput["target_file"] = event.TargetFile
	}
	if event.Content != "" {
		commonInput["content"] = event.Content
	}
	if event.DocsFile != "" {
		commonInput["docs_file"] = event.DocsFile
	}
	if event.DocsContent != "" {
		commonInput["docs_content"] = event.DocsContent
	}
	if event.UIFile != "" {
		commonInput["ui_file"] = event.UIFile
	}
	if event.UIContent != "" {
		commonInput["ui_content"] = event.UIContent
	}

	atlasTask, err := s.newTask(workflow, shared.AgentAtlas, "architecture.analysis", "Analyse requirement and produce implementation plan", shared.TaskStatusQueued, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}
	novaTask, err := s.newTask(workflow, shared.AgentNova, "backend.implementation", "Implement backend changes", shared.TaskStatusCreated, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}
	lunaTask, err := s.newTask(workflow, shared.AgentLuna, "frontend.implementation", "Evaluate and implement frontend changes", shared.TaskStatusCreated, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}
	sentinelTask, err := s.newTask(workflow, shared.AgentSentinel, "code.review", "Review implementation", shared.TaskStatusCreated, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}
	forgeTask, err := s.newTask(workflow, shared.AgentForge, "deployment.plan", "Assess deployment readiness", shared.TaskStatusCreated, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}
	hermesTask, err := s.newTask(workflow, shared.AgentHermes, "documentation.update", "Update documentation", shared.TaskStatusCreated, commonInput, now)
	if err != nil {
		return IntakeResult{}, err
	}

	tasks := []domain.Task{atlasTask, novaTask, lunaTask, sentinelTask, forgeTask, hermesTask}
	for i := range tasks {
		created, err := s.store.CreateTask(ctx, tasks[i])
		if err != nil {
			return IntakeResult{}, err
		}
		tasks[i] = created
		if _, err := s.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskCreated, "orion", workflow, created.ID, map[string]any{
			"agent":       created.Agent,
			"task_type":   created.Type,
			"status":      created.Status,
			"title":       created.Title,
			"permissions": created.Permissions,
			"tools":       created.AllowedTools,
		})); err != nil {
			return IntakeResult{}, err
		}
	}

	dependencies := []domain.TaskDependency{
		{TaskID: novaTask.ID, DependsOnTaskID: atlasTask.ID},
		{TaskID: lunaTask.ID, DependsOnTaskID: atlasTask.ID},
		{TaskID: sentinelTask.ID, DependsOnTaskID: novaTask.ID},
		{TaskID: sentinelTask.ID, DependsOnTaskID: lunaTask.ID},
		{TaskID: forgeTask.ID, DependsOnTaskID: sentinelTask.ID},
		{TaskID: hermesTask.ID, DependsOnTaskID: sentinelTask.ID},
	}

	for _, dependency := range dependencies {
		if err := s.store.CreateTaskDependency(ctx, dependency); err != nil {
			return IntakeResult{}, err
		}
	}

	if err := s.queue.PublishTask(ctx, atlasTask.ID); err != nil {
		return IntakeResult{}, err
	}
	if _, err := s.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskQueued, "orion", workflow, atlasTask.ID, map[string]any{
		"agent": string(shared.AgentAtlas),
	})); err != nil {
		return IntakeResult{}, err
	}

	return IntakeResult{Workflow: workflow, Tasks: tasks}, nil
}

func (s *Service) newTask(workflow domain.Workflow, agent shared.AgentID, taskType, title, status string, input map[string]any, now time.Time) (domain.Task, error) {
	taskPermissions, err := s.policy.PermissionsFor(agent)
	if err != nil {
		return domain.Task{}, err
	}
	allowedTools, err := s.policy.ToolsFor(agent)
	if err != nil {
		return domain.Task{}, err
	}

	return domain.Task{
		ID:           id.New("task"),
		WorkflowID:   workflow.ID,
		ProjectID:    workflow.ProjectID,
		RepositoryID: workflow.RepositoryID,
		Agent:        string(agent),
		Type:         taskType,
		Title:        title,
		Status:       status,
		Priority:     "normal",
		Permissions:  permissionsToStrings(taskPermissions),
		AllowedTools: toolsToStrings(allowedTools),
		Input:        input,
		MaxAttempts:  3,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func permissionsToStrings(values []permissions.Permission) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}

func toolsToStrings(values []tools.ToolName) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}
