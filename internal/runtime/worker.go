package runtime

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"swarm/internal/agents"
	"swarm/internal/domain"
	"swarm/packages/shared"
)

type Worker struct {
	store    domain.Store
	queue    domain.Queue
	agents   *agents.Registry
	logger   *slog.Logger
	workerID string
}

func NewWorker(store domain.Store, queue domain.Queue, registry *agents.Registry, logger *slog.Logger, workerID string) *Worker {
	return &Worker{store: store, queue: queue, agents: registry, logger: logger, workerID: workerID}
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		taskID, err := w.queue.ConsumeTask(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			return err
		}

		if err := w.ExecuteTask(ctx, taskID); err != nil {
			w.logger.Error("task execution failed", "task_id", taskID, "error", err)
		}
	}
}

func (w *Worker) ExecuteTask(ctx context.Context, taskID string) error {
	task, err := w.store.GetTask(ctx, taskID)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	task.Status = shared.TaskStatusRunning
	task.AttemptCount++
	task.UpdatedAt = now
	if _, err := w.store.UpdateTask(ctx, task); err != nil {
		return err
	}
	workflow, err := w.store.GetWorkflow(ctx, task.WorkflowID)
	if err != nil {
		return err
	}
	if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskStarted, "worker", workflow, task.ID, map[string]any{
		"agent":     task.Agent,
		"worker_id": w.workerID,
	})); err != nil {
		return err
	}
	run, err := w.store.CreateAgentRun(ctx, domain.AgentRun{
		ID:        domain.NewRunID(),
		TaskID:    task.ID,
		AgentName: task.Agent,
		Status:    shared.TaskStatusRunning,
		StartedAt: now,
	})
	if err != nil {
		return err
	}

	agent, err := w.agents.Get(task.Agent)
	if err != nil {
		return w.handleTaskFailure(ctx, workflow, task, run, err)
	}

	result, err := agent.Execute(ctx, task)
	if err != nil {
		return w.handleTaskFailure(ctx, workflow, task, run, err)
	}

	task.Status = shared.TaskStatusSucceeded
	task.Error = nil
	task.RetryAfter = nil
	task.Output = map[string]any{
		"summary":   result.Summary,
		"outputs":   result.Outputs,
		"artifacts": result.Artifacts,
	}
	task.UpdatedAt = time.Now().UTC()
	if _, err := w.store.UpdateTask(ctx, task); err != nil {
		return err
	}
	completedAt := time.Now().UTC()
	run.Status = shared.TaskStatusSucceeded
	run.CompletedAt = &completedAt
	if _, err := w.store.UpdateAgentRun(ctx, run); err != nil {
		return err
	}
	if err := w.storeArtifacts(ctx, workflow, task, result.Artifacts); err != nil {
		return err
	}
	if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskSucceeded, "worker", workflow, task.ID, map[string]any{
		"agent":   task.Agent,
		"summary": result.Summary,
	})); err != nil {
		return err
	}

	if err := w.queueReadyTasks(ctx, task.WorkflowID); err != nil {
		return err
	}

	tasks, err := w.store.ListTasksByWorkflow(ctx, task.WorkflowID)
	if err != nil {
		return err
	}

	allSucceeded := len(tasks) > 0
	for _, workflowTask := range tasks {
		if workflowTask.Status != shared.TaskStatusSucceeded {
			allSucceeded = false
			break
		}
	}

	if allSucceeded {
		workflow, err := w.store.GetWorkflow(ctx, task.WorkflowID)
		if err != nil {
			return err
		}
		workflow.Status = shared.WorkflowStatusSucceeded
		workflow.CurrentState = "architecture_analysis_completed"
		workflow.UpdatedAt = time.Now().UTC()
		if _, err := w.store.UpdateWorkflow(ctx, workflow); err != nil {
			return err
		}
		if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventWorkflowSucceeded, "worker", workflow, "", map[string]any{
			"state": workflow.CurrentState,
		})); err != nil {
			return err
		}
	}

	w.logger.Info("task completed", "task_id", task.ID, "agent", task.Agent, "worker_id", w.workerID)
	return nil
}

func (w *Worker) handleTaskFailure(ctx context.Context, workflow domain.Workflow, task domain.Task, run domain.AgentRun, failure error) error {
	now := time.Now().UTC()
	run.Status = shared.TaskStatusFailed
	run.CompletedAt = &now
	run.Error = map[string]any{"message": failure.Error()}
	_, _ = w.store.UpdateAgentRun(ctx, run)

	task.Error = map[string]any{
		"message": failure.Error(),
	}
	task.UpdatedAt = now

	if task.MaxAttempts <= 0 {
		task.MaxAttempts = 1
	}

	if task.AttemptCount < task.MaxAttempts {
		retryAfter := now.Add(backoffForAttempt(task.AttemptCount))
		task.Status = shared.TaskStatusRetryScheduled
		task.RetryAfter = &retryAfter
		if _, err := w.store.UpdateTask(ctx, task); err != nil {
			return err
		}
		if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskRetryScheduled, "worker", workflow, task.ID, map[string]any{
			"agent":         task.Agent,
			"error":         failure.Error(),
			"attempt_count": task.AttemptCount,
			"max_attempts":  task.MaxAttempts,
			"retry_after":   retryAfter,
		})); err != nil {
			return err
		}

		task.Status = shared.TaskStatusQueued
		task.UpdatedAt = time.Now().UTC()
		if _, err := w.store.UpdateTask(ctx, task); err != nil {
			return err
		}
		if err := w.queue.PublishTask(ctx, task.ID); err != nil {
			return err
		}
		if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskQueued, "worker", workflow, task.ID, map[string]any{
			"agent": task.Agent,
			"retry": true,
		})); err != nil {
			return err
		}
		return failure
	}

	task.Status = shared.TaskStatusDeadLettered
	if _, err := w.store.UpdateTask(ctx, task); err != nil {
		return err
	}
	if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskFailed, "worker", workflow, task.ID, map[string]any{
		"agent":         task.Agent,
		"error":         failure.Error(),
		"attempt_count": task.AttemptCount,
		"max_attempts":  task.MaxAttempts,
	})); err != nil {
		return err
	}
	if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskDeadLettered, "worker", workflow, task.ID, map[string]any{
		"agent": task.Agent,
		"error": failure.Error(),
	})); err != nil {
		return err
	}

	workflow.Status = shared.WorkflowStatusFailed
	workflow.CurrentState = "failed"
	workflow.UpdatedAt = time.Now().UTC()
	if _, err := w.store.UpdateWorkflow(ctx, workflow); err != nil {
		return err
	}
	if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventWorkflowFailed, "worker", workflow, "", map[string]any{
		"failed_task_id": task.ID,
		"agent":          task.Agent,
		"error":          failure.Error(),
	})); err != nil {
		return err
	}
	return failure
}

func (w *Worker) storeArtifacts(ctx context.Context, workflow domain.Workflow, task domain.Task, artifacts []domain.Artifact) error {
	for _, artifact := range artifacts {
		if _, err := w.store.CreateArtifact(ctx, domain.StoredArtifact{
			ID:           domain.NewArtifactID(),
			ProjectID:    workflow.ProjectID,
			RepositoryID: workflow.RepositoryID,
			WorkflowID:   workflow.ID,
			TaskID:       task.ID,
			Type:         artifact.Type,
			Name:         artifact.Name,
			URI:          artifact.URI,
			Metadata:     artifact.Data,
			CreatedAt:    time.Now().UTC(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func backoffForAttempt(attempt int) time.Duration {
	if attempt <= 0 {
		return 30 * time.Second
	}
	delay := 30 * time.Second
	for i := 1; i < attempt; i++ {
		delay *= 2
		if delay > 10*time.Minute {
			return 10 * time.Minute
		}
	}
	return delay
}

func (w *Worker) queueReadyTasks(ctx context.Context, workflowID string) error {
	tasks, err := w.store.ListTasksByWorkflow(ctx, workflowID)
	if err != nil {
		return err
	}

	taskByID := make(map[string]domain.Task, len(tasks))
	for _, task := range tasks {
		taskByID[task.ID] = task
	}

	for _, task := range tasks {
		if task.Status != shared.TaskStatusCreated {
			continue
		}

		dependencies, err := w.store.ListDependenciesForTask(ctx, task.ID)
		if err != nil {
			return err
		}

		ready := true
		for _, dependency := range dependencies {
			dependencyTask, ok := taskByID[dependency.DependsOnTaskID]
			if !ok || dependencyTask.Status != shared.TaskStatusSucceeded {
				ready = false
				break
			}
		}

		if !ready {
			continue
		}

		task.Status = shared.TaskStatusQueued
		task.UpdatedAt = time.Now().UTC()
		if _, err := w.store.UpdateTask(ctx, task); err != nil {
			return err
		}
		if err := w.queue.PublishTask(ctx, task.ID); err != nil {
			return err
		}
		workflow, err := w.store.GetWorkflow(ctx, workflowID)
		if err != nil {
			return err
		}
		if _, err := w.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskQueued, "worker", workflow, task.ID, map[string]any{
			"agent": task.Agent,
		})); err != nil {
			return err
		}
		w.logger.Info("task queued", "task_id", task.ID, "agent", task.Agent, "workflow_id", workflowID)
	}

	return nil
}
