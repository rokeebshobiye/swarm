package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"swarm/internal/domain"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, databaseURL string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &PostgresStore{pool: pool}, nil
}

func (s *PostgresStore) Close() {
	s.pool.Close()
}

func (s *PostgresStore) CreateWorkflow(ctx context.Context, workflow domain.Workflow) (domain.Workflow, error) {
	sourceEvent, err := json.Marshal(workflow.SourceEvent)
	if err != nil {
		return domain.Workflow{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO workflows (id, project_id, repository_id, type, status, current_state, source_event, created_at, updated_at)
		VALUES ($1, $2, nullif($3, ''), $4, $5, $6, $7, $8, $9)
	`, workflow.ID, workflow.ProjectID, workflow.RepositoryID, workflow.Type, workflow.Status, workflow.CurrentState, sourceEvent, workflow.CreatedAt, workflow.UpdatedAt)
	return workflow, err
}

func (s *PostgresStore) GetWorkflow(ctx context.Context, id string) (domain.Workflow, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, project_id, repository_id, type, status, current_state, source_event, created_at, updated_at
		FROM workflows
		WHERE id = $1
	`, id)
	return scanWorkflow(row)
}

func (s *PostgresStore) ListWorkflows(ctx context.Context, limit int) ([]domain.Workflow, error) {
	if limit <= 0 {
		limit = 25
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, type, status, current_state, source_event, created_at, updated_at
		FROM workflows
		ORDER BY updated_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	workflows := make([]domain.Workflow, 0)
	for rows.Next() {
		workflow, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		workflows = append(workflows, workflow)
	}
	return workflows, rows.Err()
}

func (s *PostgresStore) UpdateWorkflow(ctx context.Context, workflow domain.Workflow) (domain.Workflow, error) {
	sourceEvent, err := json.Marshal(workflow.SourceEvent)
	if err != nil {
		return domain.Workflow{}, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE workflows
		SET project_id = $2,
		    repository_id = nullif($3, ''),
		    type = $4,
		    status = $5,
		    current_state = $6,
		    source_event = $7,
		    updated_at = $8
		WHERE id = $1
	`, workflow.ID, workflow.ProjectID, workflow.RepositoryID, workflow.Type, workflow.Status, workflow.CurrentState, sourceEvent, workflow.UpdatedAt)
	if err != nil {
		return domain.Workflow{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.Workflow{}, ErrNotFound
	}
	return workflow, nil
}

func (s *PostgresStore) CreateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	input, err := json.Marshal(task.Input)
	if err != nil {
		return domain.Task{}, err
	}
	permissions, err := json.Marshal(task.Permissions)
	if err != nil {
		return domain.Task{}, err
	}
	allowedTools, err := json.Marshal(task.AllowedTools)
	if err != nil {
		return domain.Task{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO tasks (id, workflow_id, project_id, repository_id, assigned_agent, task_type, title, status, priority, permissions, allowed_tools, input, output, error, attempt_count, max_attempts, retry_after, created_at, updated_at)
		VALUES ($1, $2, $3, nullif($4, ''), $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`, task.ID, task.WorkflowID, task.ProjectID, task.RepositoryID, task.Agent, task.Type, task.Title, task.Status, task.Priority, permissions, allowedTools, input, jsonOrNil(task.Output), jsonOrNil(task.Error), task.AttemptCount, task.MaxAttempts, task.RetryAfter, task.CreatedAt, task.UpdatedAt)
	return task, err
}

func (s *PostgresStore) GetTask(ctx context.Context, id string) (domain.Task, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, workflow_id, project_id, repository_id, assigned_agent, task_type, title, status, priority, permissions, allowed_tools, input, output, error, attempt_count, max_attempts, retry_after, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`, id)
	return scanTask(row)
}

func (s *PostgresStore) ListTasksByWorkflow(ctx context.Context, workflowID string) ([]domain.Task, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workflow_id, project_id, repository_id, assigned_agent, task_type, title, status, priority, permissions, allowed_tools, input, output, error, attempt_count, max_attempts, retry_after, created_at, updated_at
		FROM tasks
		WHERE workflow_id = $1
		ORDER BY created_at ASC
	`, workflowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *PostgresStore) ListRetryScheduledTasksDue(ctx context.Context, dueAt time.Time) ([]domain.Task, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, workflow_id, project_id, repository_id, assigned_agent, task_type, title, status, priority, permissions, allowed_tools, input, output, error, attempt_count, max_attempts, retry_after, created_at, updated_at
		FROM tasks
		WHERE status = 'retry_scheduled'
		  AND retry_after IS NOT NULL
		  AND retry_after <= $1
		ORDER BY retry_after ASC
	`, dueAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (s *PostgresStore) UpdateTask(ctx context.Context, task domain.Task) (domain.Task, error) {
	input, err := json.Marshal(task.Input)
	if err != nil {
		return domain.Task{}, err
	}
	permissions, err := json.Marshal(task.Permissions)
	if err != nil {
		return domain.Task{}, err
	}
	allowedTools, err := json.Marshal(task.AllowedTools)
	if err != nil {
		return domain.Task{}, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE tasks
		SET workflow_id = $2,
		    project_id = $3,
		    repository_id = nullif($4, ''),
		    assigned_agent = $5,
		    task_type = $6,
		    title = $7,
		    status = $8,
		    priority = $9,
		    permissions = $10,
		    allowed_tools = $11,
		    input = $12,
		    output = $13,
		    error = $14,
		    attempt_count = $15,
		    max_attempts = $16,
		    retry_after = $17,
		    updated_at = $18
		WHERE id = $1
	`, task.ID, task.WorkflowID, task.ProjectID, task.RepositoryID, task.Agent, task.Type, task.Title, task.Status, task.Priority, permissions, allowedTools, input, jsonOrNil(task.Output), jsonOrNil(task.Error), task.AttemptCount, task.MaxAttempts, task.RetryAfter, task.UpdatedAt)
	if err != nil {
		return domain.Task{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.Task{}, ErrNotFound
	}
	return task, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanWorkflow(row taskScanner) (domain.Workflow, error) {
	var workflow domain.Workflow
	var sourceEvent []byte
	var repositoryID *string
	err := row.Scan(&workflow.ID, &workflow.ProjectID, &repositoryID, &workflow.Type, &workflow.Status, &workflow.CurrentState, &sourceEvent, &workflow.CreatedAt, &workflow.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Workflow{}, ErrNotFound
		}
		return domain.Workflow{}, err
	}
	if repositoryID != nil {
		workflow.RepositoryID = *repositoryID
	}
	if err := json.Unmarshal(sourceEvent, &workflow.SourceEvent); err != nil {
		return domain.Workflow{}, err
	}
	return workflow, nil
}

func scanTask(row taskScanner) (domain.Task, error) {
	var task domain.Task
	var repositoryID *string
	var permissions []byte
	var allowedTools []byte
	var input []byte
	var output []byte
	var taskErr []byte
	err := row.Scan(&task.ID, &task.WorkflowID, &task.ProjectID, &repositoryID, &task.Agent, &task.Type, &task.Title, &task.Status, &task.Priority, &permissions, &allowedTools, &input, &output, &taskErr, &task.AttemptCount, &task.MaxAttempts, &task.RetryAfter, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return domain.Task{}, ErrNotFound
		}
		return domain.Task{}, err
	}
	if repositoryID != nil {
		task.RepositoryID = *repositoryID
	}
	if err := json.Unmarshal(permissions, &task.Permissions); err != nil {
		return domain.Task{}, err
	}
	if err := json.Unmarshal(allowedTools, &task.AllowedTools); err != nil {
		return domain.Task{}, err
	}
	if err := json.Unmarshal(input, &task.Input); err != nil {
		return domain.Task{}, err
	}
	if len(output) > 0 {
		if err := json.Unmarshal(output, &task.Output); err != nil {
			return domain.Task{}, err
		}
	}
	if len(taskErr) > 0 {
		if err := json.Unmarshal(taskErr, &task.Error); err != nil {
			return domain.Task{}, err
		}
	}
	return task, nil
}

func (s *PostgresStore) CreateTaskDependency(ctx context.Context, dependency domain.TaskDependency) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO task_dependencies (task_id, depends_on_task_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, dependency.TaskID, dependency.DependsOnTaskID)
	return err
}

func (s *PostgresStore) ListDependenciesForTask(ctx context.Context, taskID string) ([]domain.TaskDependency, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT task_id, depends_on_task_id
		FROM task_dependencies
		WHERE task_id = $1
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dependencies := make([]domain.TaskDependency, 0)
	for rows.Next() {
		var dependency domain.TaskDependency
		if err := rows.Scan(&dependency.TaskID, &dependency.DependsOnTaskID); err != nil {
			return nil, err
		}
		dependencies = append(dependencies, dependency)
	}
	return dependencies, rows.Err()
}

func (s *PostgresStore) CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error) {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return domain.Event{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO events (id, project_id, repository_id, workflow_id, task_id, type, source, payload, occurred_at)
		VALUES ($1, nullif($2, ''), nullif($3, ''), nullif($4, ''), nullif($5, ''), $6, $7, $8, $9)
	`, event.ID, event.ProjectID, event.RepositoryID, event.WorkflowID, event.TaskID, event.Type, event.Source, payload, event.OccurredAt)
	return event, err
}

func (s *PostgresStore) ListEventsByWorkflow(ctx context.Context, workflowID string) ([]domain.Event, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, task_id, type, source, payload, occurred_at
		FROM events
		WHERE workflow_id = $1
		ORDER BY occurred_at ASC
	`, workflowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows)
}

func (s *PostgresStore) ListEventsByTask(ctx context.Context, taskID string) ([]domain.Event, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, task_id, type, source, payload, occurred_at
		FROM events
		WHERE task_id = $1
		ORDER BY occurred_at ASC
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows)
}

type eventRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanEvents(rows eventRows) ([]domain.Event, error) {
	events := make([]domain.Event, 0)
	for rows.Next() {
		var event domain.Event
		var projectID, repositoryID, workflowID, taskID *string
		var payload []byte
		if err := rows.Scan(&event.ID, &projectID, &repositoryID, &workflowID, &taskID, &event.Type, &event.Source, &payload, &event.OccurredAt); err != nil {
			return nil, err
		}
		if projectID != nil {
			event.ProjectID = *projectID
		}
		if repositoryID != nil {
			event.RepositoryID = *repositoryID
		}
		if workflowID != nil {
			event.WorkflowID = *workflowID
		}
		if taskID != nil {
			event.TaskID = *taskID
		}
		if err := json.Unmarshal(payload, &event.Payload); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (s *PostgresStore) CreateAgentRun(ctx context.Context, run domain.AgentRun) (domain.AgentRun, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO agent_runs (id, task_id, agent_name, status, started_at, completed_at, llm_provider, llm_model, prompt_tokens, completion_tokens, cost_usd, error)
		VALUES ($1, $2, $3, $4, $5, $6, nullif($7, ''), nullif($8, ''), $9, $10, $11, $12)
	`, run.ID, run.TaskID, run.AgentName, run.Status, run.StartedAt, run.CompletedAt, run.LLMProvider, run.LLMModel, run.PromptTokens, run.CompletionTokens, run.CostUSD, jsonOrNil(run.Error))
	return run, err
}

func (s *PostgresStore) UpdateAgentRun(ctx context.Context, run domain.AgentRun) (domain.AgentRun, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE agent_runs
		SET task_id = $2,
		    agent_name = $3,
		    status = $4,
		    started_at = $5,
		    completed_at = $6,
		    llm_provider = nullif($7, ''),
		    llm_model = nullif($8, ''),
		    prompt_tokens = $9,
		    completion_tokens = $10,
		    cost_usd = $11,
		    error = $12
		WHERE id = $1
	`, run.ID, run.TaskID, run.AgentName, run.Status, run.StartedAt, run.CompletedAt, run.LLMProvider, run.LLMModel, run.PromptTokens, run.CompletionTokens, run.CostUSD, jsonOrNil(run.Error))
	if err != nil {
		return domain.AgentRun{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.AgentRun{}, ErrNotFound
	}
	return run, nil
}

func (s *PostgresStore) ListAgentRunsByTask(ctx context.Context, taskID string) ([]domain.AgentRun, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, task_id, agent_name, status, started_at, completed_at, llm_provider, llm_model, prompt_tokens, completion_tokens, cost_usd, error
		FROM agent_runs
		WHERE task_id = $1
		ORDER BY started_at ASC
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := make([]domain.AgentRun, 0)
	for rows.Next() {
		var run domain.AgentRun
		var provider, model *string
		var runErr []byte
		if err := rows.Scan(&run.ID, &run.TaskID, &run.AgentName, &run.Status, &run.StartedAt, &run.CompletedAt, &provider, &model, &run.PromptTokens, &run.CompletionTokens, &run.CostUSD, &runErr); err != nil {
			return nil, err
		}
		if provider != nil {
			run.LLMProvider = *provider
		}
		if model != nil {
			run.LLMModel = *model
		}
		if len(runErr) > 0 {
			if err := json.Unmarshal(runErr, &run.Error); err != nil {
				return nil, err
			}
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (s *PostgresStore) CreateArtifact(ctx context.Context, artifact domain.StoredArtifact) (domain.StoredArtifact, error) {
	metadata, err := json.Marshal(artifact.Metadata)
	if err != nil {
		return domain.StoredArtifact{}, err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO artifacts (id, project_id, repository_id, workflow_id, task_id, type, name, uri, metadata, created_at)
		VALUES ($1, $2, nullif($3, ''), nullif($4, ''), nullif($5, ''), $6, $7, $8, $9, $10)
	`, artifact.ID, artifact.ProjectID, artifact.RepositoryID, artifact.WorkflowID, artifact.TaskID, artifact.Type, artifact.Name, artifact.URI, metadata, artifact.CreatedAt)
	return artifact, err
}

func (s *PostgresStore) ListArtifactsByWorkflow(ctx context.Context, workflowID string) ([]domain.StoredArtifact, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, task_id, type, name, uri, metadata, created_at
		FROM artifacts
		WHERE workflow_id = $1
		ORDER BY created_at ASC
	`, workflowID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArtifacts(rows)
}

func (s *PostgresStore) ListArtifactsByTask(ctx context.Context, taskID string) ([]domain.StoredArtifact, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, task_id, type, name, uri, metadata, created_at
		FROM artifacts
		WHERE task_id = $1
		ORDER BY created_at ASC
	`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanArtifacts(rows)
}

type artifactRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanArtifacts(rows artifactRows) ([]domain.StoredArtifact, error) {
	artifacts := make([]domain.StoredArtifact, 0)
	for rows.Next() {
		var artifact domain.StoredArtifact
		var repositoryID, workflowID, taskID *string
		var metadata []byte
		if err := rows.Scan(&artifact.ID, &artifact.ProjectID, &repositoryID, &workflowID, &taskID, &artifact.Type, &artifact.Name, &artifact.URI, &metadata, &artifact.CreatedAt); err != nil {
			return nil, err
		}
		if repositoryID != nil {
			artifact.RepositoryID = *repositoryID
		}
		if workflowID != nil {
			artifact.WorkflowID = *workflowID
		}
		if taskID != nil {
			artifact.TaskID = *taskID
		}
		if err := json.Unmarshal(metadata, &artifact.Metadata); err != nil {
			return nil, err
		}
		artifacts = append(artifacts, artifact)
	}
	return artifacts, rows.Err()
}

func jsonOrNil(value map[string]any) any {
	if value == nil {
		return nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf(`{"marshal_error":%q}`, err.Error())
	}
	return encoded
}
