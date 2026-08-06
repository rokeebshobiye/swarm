package orion_test

import (
	"context"
	"testing"

	atlasagent "swarm/agents/atlas"
	"swarm/internal/agents"
	"swarm/internal/orion"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
	"swarm/packages/shared"
)

func TestIssueOpenedCreatesAtlasTaskAndWorkerCompletesWorkflow(t *testing.T) {
	ctx := context.Background()
	store := memstore.NewMemoryStore()
	queue := memqueue.NewMemoryQueue(10)
	orionService := orion.NewService(store, queue)
	worker := runtime.NewWorker(store, queue, agents.NewRegistry(atlasagent.Agent{}), nilLogger(t), "test-worker")

	result, err := orionService.HandleGitHubIssueOpened(ctx, orion.GitHubIssueEvent{
		ProjectID:   "project-test",
		IssueNumber: 42,
		Title:       "Add billing webhook handler",
		Body:        "Validate signatures and process events idempotently.",
	})
	if err != nil {
		t.Fatalf("handle issue opened: %v", err)
	}

	if result.Workflow.Status != shared.WorkflowStatusRunning {
		t.Fatalf("workflow status = %q, want %q", result.Workflow.Status, shared.WorkflowStatusRunning)
	}
	if result.Task.Agent != string(shared.AgentAtlas) {
		t.Fatalf("task agent = %q, want atlas", result.Task.Agent)
	}
	if result.Task.Status != shared.TaskStatusQueued {
		t.Fatalf("task status = %q, want queued", result.Task.Status)
	}

	if err := worker.ExecuteTask(ctx, result.Task.ID); err != nil {
		t.Fatalf("execute task: %v", err)
	}

	task, err := store.GetTask(ctx, result.Task.ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if task.Status != shared.TaskStatusSucceeded {
		t.Fatalf("task status = %q, want succeeded", task.Status)
	}
	if task.Output["summary"] == "" {
		t.Fatal("task output summary is empty")
	}

	workflow, err := store.GetWorkflow(ctx, result.Workflow.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if workflow.Status != shared.WorkflowStatusSucceeded {
		t.Fatalf("workflow status = %q, want succeeded", workflow.Status)
	}
}
