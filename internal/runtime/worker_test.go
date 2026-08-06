package runtime_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"swarm/internal/agents"
	"swarm/internal/domain"
	"swarm/internal/platform/id"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
	agentsdk "swarm/packages/agent-sdk"
	"swarm/packages/shared"
)

func TestWorkerRetriesAndDeadLettersFailedTask(t *testing.T) {
	ctx := context.Background()
	store := memstore.NewMemoryStore()
	queue := memqueue.NewMemoryQueue(10)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	worker := runtime.NewWorker(store, queue, agents.NewRegistry(failingAgent{}), logger, "test-worker")
	scheduler := runtime.NewScheduler(store, queue, logger, time.Second)

	now := time.Now().UTC()
	workflow, err := store.CreateWorkflow(ctx, domain.Workflow{
		ID:           id.New("wf"),
		ProjectID:    "proj_test",
		Type:         "test.workflow",
		Status:       shared.WorkflowStatusRunning,
		CurrentState: "running",
		CreatedAt:    now,
		UpdatedAt:    now,
	})
	if err != nil {
		t.Fatalf("create workflow: %v", err)
	}

	task, err := store.CreateTask(ctx, domain.Task{
		ID:          id.New("task"),
		WorkflowID:  workflow.ID,
		ProjectID:   workflow.ProjectID,
		Agent:       "failing",
		Type:        "test.fail",
		Status:      shared.TaskStatusQueued,
		Priority:    "normal",
		Input:       map[string]any{"test": true},
		MaxAttempts: 2,
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if err := worker.ExecuteTask(ctx, task.ID); err == nil {
		t.Fatal("first execute error is nil")
	}
	task, err = store.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get task after first failure: %v", err)
	}
	if task.Status != shared.TaskStatusRetryScheduled {
		t.Fatalf("task status after first failure = %q, want retry_scheduled", task.Status)
	}
	if task.AttemptCount != 1 {
		t.Fatalf("attempt count after first failure = %d, want 1", task.AttemptCount)
	}
	if task.RetryAfter == nil {
		t.Fatal("retry_after is nil after first failure")
	}

	if err := scheduler.EnqueueDueRetries(ctx, task.RetryAfter.Add(-time.Second)); err != nil {
		t.Fatalf("enqueue pre-due retries: %v", err)
	}
	task, err = store.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get task before retry due: %v", err)
	}
	if task.Status != shared.TaskStatusRetryScheduled {
		t.Fatalf("task status before retry due = %q, want retry_scheduled", task.Status)
	}

	if err := scheduler.EnqueueDueRetries(ctx, task.RetryAfter.Add(time.Second)); err != nil {
		t.Fatalf("enqueue due retries: %v", err)
	}
	task, err = store.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get task after scheduler: %v", err)
	}
	if task.Status != shared.TaskStatusQueued {
		t.Fatalf("task status after scheduler = %q, want queued", task.Status)
	}

	retryTaskID, err := queue.ConsumeTask(ctx)
	if err != nil {
		t.Fatalf("consume retry task: %v", err)
	}
	if retryTaskID != task.ID {
		t.Fatalf("retry task id = %q, want %q", retryTaskID, task.ID)
	}

	if err := worker.ExecuteTask(ctx, task.ID); err == nil {
		t.Fatal("second execute error is nil")
	}
	task, err = store.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get task after second failure: %v", err)
	}
	if task.Status != shared.TaskStatusDeadLettered {
		t.Fatalf("task status after second failure = %q, want dead_lettered", task.Status)
	}

	workflow, err = store.GetWorkflow(ctx, workflow.ID)
	if err != nil {
		t.Fatalf("get workflow after dead letter: %v", err)
	}
	if workflow.Status != shared.WorkflowStatusFailed {
		t.Fatalf("workflow status = %q, want failed", workflow.Status)
	}

	events, err := store.ListEventsByTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("list task events: %v", err)
	}
	if !hasEvent(events, domain.EventTaskRetryScheduled) {
		t.Fatalf("missing %s event", domain.EventTaskRetryScheduled)
	}
	if !hasEvent(events, domain.EventTaskDeadLettered) {
		t.Fatalf("missing %s event", domain.EventTaskDeadLettered)
	}
}

type failingAgent struct{}

func (failingAgent) Name() string {
	return "failing"
}

func (failingAgent) Capabilities() []string {
	return []string{"test.fail"}
}

func (failingAgent) Execute(context.Context, agentsdk.Task) (agentsdk.Result, error) {
	return agentsdk.Result{}, errors.New("intentional failure")
}

func hasEvent(events []domain.Event, eventType string) bool {
	for _, event := range events {
		if event.Type == eventType {
			return true
		}
	}
	return false
}
