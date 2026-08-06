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
	task.UpdatedAt = now
	if _, err := w.store.UpdateTask(ctx, task); err != nil {
		return err
	}

	agent, err := w.agents.Get(task.Agent)
	if err != nil {
		task.Status = shared.TaskStatusFailed
		task.UpdatedAt = time.Now().UTC()
		_, _ = w.store.UpdateTask(ctx, task)
		return err
	}

	result, err := agent.Execute(ctx, task)
	if err != nil {
		task.Status = shared.TaskStatusFailed
		task.UpdatedAt = time.Now().UTC()
		task.Output = map[string]any{"error": err.Error()}
		_, _ = w.store.UpdateTask(ctx, task)
		return err
	}

	task.Status = shared.TaskStatusSucceeded
	task.Output = map[string]any{
		"summary":   result.Summary,
		"outputs":   result.Outputs,
		"artifacts": result.Artifacts,
	}
	task.UpdatedAt = time.Now().UTC()
	if _, err := w.store.UpdateTask(ctx, task); err != nil {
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
	}

	w.logger.Info("task completed", "task_id", task.ID, "agent", task.Agent, "worker_id", w.workerID)
	return nil
}
