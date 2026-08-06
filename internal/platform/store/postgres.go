package store

import (
	"context"
	"encoding/json"
	"fmt"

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
	var workflow domain.Workflow
	var sourceEvent []byte
	var repositoryID *string
	err := s.pool.QueryRow(ctx, `
		SELECT id, project_id, repository_id, type, status, current_state, source_event, created_at, updated_at
		FROM workflows
		WHERE id = $1
	`, id).Scan(&workflow.ID, &workflow.ProjectID, &repositoryID, &workflow.Type, &workflow.Status, &workflow.CurrentState, &sourceEvent, &workflow.CreatedAt, &workflow.UpdatedAt)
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
