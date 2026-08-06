package runtime

import (
	"context"
	"log/slog"
	"time"

	"swarm/internal/domain"
	"swarm/packages/shared"
)

type Scheduler struct {
	store    domain.Store
	queue    domain.Queue
	logger   *slog.Logger
	interval time.Duration
}

func NewScheduler(store domain.Store, queue domain.Queue, logger *slog.Logger, interval time.Duration) *Scheduler {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &Scheduler{store: store, queue: queue, logger: logger, interval: interval}
}

func (s *Scheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		if err := s.EnqueueDueRetries(ctx, time.Now().UTC()); err != nil && s.logger != nil {
			s.logger.Error("retry scheduler failed", "error", err)
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *Scheduler) EnqueueDueRetries(ctx context.Context, dueAt time.Time) error {
	tasks, err := s.store.ListRetryScheduledTasksDue(ctx, dueAt)
	if err != nil {
		return err
	}

	for _, task := range tasks {
		workflow, err := s.store.GetWorkflow(ctx, task.WorkflowID)
		if err != nil {
			return err
		}

		task.Status = shared.TaskStatusQueued
		task.RetryAfter = nil
		task.UpdatedAt = time.Now().UTC()
		if _, err := s.store.UpdateTask(ctx, task); err != nil {
			return err
		}
		if err := s.queue.PublishTask(ctx, task.ID); err != nil {
			return err
		}
		if _, err := s.store.CreateEvent(ctx, domain.NewEvent(domain.EventTaskQueued, "scheduler", workflow, task.ID, map[string]any{
			"agent": task.Agent,
			"retry": true,
		})); err != nil {
			return err
		}
		if s.logger != nil {
			s.logger.Info("retry task queued", "task_id", task.ID, "agent", task.Agent, "workflow_id", task.WorkflowID)
		}
	}

	return nil
}
