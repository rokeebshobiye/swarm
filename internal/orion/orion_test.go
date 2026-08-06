package orion_test

import (
	"context"
	"testing"

	atlasagent "swarm/agents/atlas"
	forgeagent "swarm/agents/forge"
	hermesagent "swarm/agents/hermes"
	lunaagent "swarm/agents/luna"
	novaagent "swarm/agents/nova"
	sentinelagent "swarm/agents/sentinel"
	"swarm/internal/agents"
	"swarm/internal/domain"
	"swarm/internal/orion"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
	"swarm/packages/shared"
)

func TestIssueOpenedCreatesMVPTasksAndWorkerCompletesWorkflow(t *testing.T) {
	ctx := context.Background()
	store := memstore.NewMemoryStore()
	queue := memqueue.NewMemoryQueue(10)
	orionService := orion.NewService(store, queue)
	worker := runtime.NewWorker(store, queue, agents.NewRegistry(
		atlasagent.Agent{},
		novaagent.Agent{},
		lunaagent.Agent{},
		sentinelagent.Agent{},
		forgeagent.Agent{},
		hermesagent.Agent{},
	), nilLogger(t), "test-worker")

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
	if len(result.Tasks) != 6 {
		t.Fatalf("task count = %d, want 6", len(result.Tasks))
	}

	taskByAgent := map[string]string{}
	for _, task := range result.Tasks {
		taskByAgent[task.Agent] = task.ID
	}
	taskByAgentObject := map[string]domainTask{}
	for _, task := range result.Tasks {
		taskByAgentObject[task.Agent] = domainTask{allowedTools: task.AllowedTools, permissions: task.Permissions}
	}

	if result.Tasks[0].Agent != string(shared.AgentAtlas) || result.Tasks[0].Status != shared.TaskStatusQueued {
		t.Fatalf("first task = %s/%s, want atlas/queued", result.Tasks[0].Agent, result.Tasks[0].Status)
	}
	assertContains(t, taskByAgentObject[string(shared.AgentNova)].allowedTools, "github.open_pr")
	assertNotContains(t, taskByAgentObject[string(shared.AgentSentinel)].allowedTools, "github.open_pr")
	assertContains(t, taskByAgentObject[string(shared.AgentAtlas)].permissions, "llm.invoke")

	for i := 0; i < len(result.Tasks); i++ {
		taskID, err := queue.ConsumeTask(ctx)
		if err != nil {
			t.Fatalf("consume task: %v", err)
		}
		if err := worker.ExecuteTask(ctx, taskID); err != nil {
			t.Fatalf("execute task %s: %v", taskID, err)
		}
	}

	for agent, taskID := range taskByAgent {
		task, err := store.GetTask(ctx, taskID)
		if err != nil {
			t.Fatalf("get task for %s: %v", agent, err)
		}
		if task.Status != shared.TaskStatusSucceeded {
			t.Fatalf("%s task status = %q, want succeeded", agent, task.Status)
		}
		if task.Output["summary"] == "" {
			t.Fatalf("%s task output summary is empty", agent)
		}
		runs, err := store.ListAgentRunsByTask(ctx, taskID)
		if err != nil {
			t.Fatalf("list agent runs for %s: %v", agent, err)
		}
		if len(runs) != 1 {
			t.Fatalf("%s run count = %d, want 1", agent, len(runs))
		}
		if runs[0].Status != shared.TaskStatusSucceeded {
			t.Fatalf("%s run status = %q, want succeeded", agent, runs[0].Status)
		}
	}

	artifacts, err := store.ListArtifactsByTask(ctx, taskByAgent[string(shared.AgentAtlas)])
	if err != nil {
		t.Fatalf("list atlas artifacts: %v", err)
	}
	if len(artifacts) != 1 {
		t.Fatalf("atlas artifact count = %d, want 1", len(artifacts))
	}
	if artifacts[0].Type != "architecture_plan" {
		t.Fatalf("atlas artifact type = %q, want architecture_plan", artifacts[0].Type)
	}

	workflow, err := store.GetWorkflow(ctx, result.Workflow.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if workflow.Status != shared.WorkflowStatusSucceeded {
		t.Fatalf("workflow status = %q, want succeeded", workflow.Status)
	}

	events, err := store.ListEventsByWorkflow(ctx, result.Workflow.ID)
	if err != nil {
		t.Fatalf("list workflow events: %v", err)
	}
	assertEventTypes(t, events, []string{
		"workflow.created",
		"task.created",
		"task.queued",
		"task.started",
		"task.succeeded",
		"workflow.succeeded",
	})
}

func TestIssueOpenedStampsRepositoryWorkspaceCoordinationInput(t *testing.T) {
	ctx := context.Background()
	store := memstore.NewMemoryStore()
	queue := memqueue.NewMemoryQueue(10)
	orionService := orion.NewService(store, queue)

	result, err := orionService.HandleGitHubIssueOpened(ctx, orion.GitHubIssueEvent{
		ProjectID:          "project-test",
		Repository:         "/tmp/repository",
		RepositoryFullName: "stacklab/swarm",
		BaseRef:            "main",
		IssueNumber:        43,
		Title:              "Update repository",
		Body:               "Coordinate agents through one workspace.",
	})
	if err != nil {
		t.Fatalf("handle issue opened: %v", err)
	}

	for _, task := range result.Tasks {
		if task.Input["workspace_id"] != result.Workflow.ID {
			t.Fatalf("%s workspace_id = %v, want %s", task.Agent, task.Input["workspace_id"], result.Workflow.ID)
		}
		if task.Input["base_ref"] != "main" {
			t.Fatalf("%s base_ref = %v, want main", task.Agent, task.Input["base_ref"])
		}
		if task.Input["repository_full_name"] != "stacklab/swarm" {
			t.Fatalf("%s repository_full_name = %v, want stacklab/swarm", task.Agent, task.Input["repository_full_name"])
		}
	}
}

type domainTask struct {
	allowedTools []string
	permissions  []string
}

func assertContains(t *testing.T, values []string, expected string) {
	t.Helper()
	for _, value := range values {
		if value == expected {
			return
		}
	}
	t.Fatalf("%q not found in %v", expected, values)
}

func assertNotContains(t *testing.T, values []string, unexpected string) {
	t.Helper()
	for _, value := range values {
		if value == unexpected {
			t.Fatalf("%q unexpectedly found in %v", unexpected, values)
		}
	}
}

func assertEventTypes(t *testing.T, events []domain.Event, expectedTypes []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, event := range events {
		seen[event.Type] = true
	}
	for _, expectedType := range expectedTypes {
		if !seen[expectedType] {
			t.Fatalf("event type %q not found in %v", expectedType, seen)
		}
	}
}
