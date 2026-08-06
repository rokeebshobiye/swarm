package nova

import (
	"context"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Nova backend engineering agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
}

func (Agent) Name() string {
	return "nova"
}

func (Agent) Capabilities() []string {
	return []string{"backend.implementation"}
}

func (a Agent) Execute(ctx context.Context, task agentsdk.Task) (agentsdk.Result, error) {
	repository, _ := task.Input["repository"].(string)
	branch, _ := task.Input["branch"].(string)
	if repository != "" && a.WorkspaceManager != nil {
		var result agentsdk.Result
		err := a.WorkspaceManager.WithLock(workspaceID(task), func() error {
			var executeErr error
			result, executeErr = a.executeWithWorkspace(ctx, task, repository, branch)
			return executeErr
		})
		return result, err
	}

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "nova",
		Status:  "succeeded",
		Summary: "Nova placeholder completed. Real repository editing will be added after the orchestration spine is stable.",
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	targetFile, _ := task.Input["target_file"].(string)
	if targetFile == "" {
		targetFile = "docs/nova-implementation.md"
	}
	requirement, _ := task.Input["requirement"].(string)
	content, _ := task.Input["content"].(string)
	if content == "" {
		content = fmt.Sprintf("# Nova Implementation Notes\n\nRequirement:\n\n%s\n\nStatus: deterministic MVP implementation pass completed.\n", requirement)
	}

	ws, err := a.WorkspaceManager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID:    workspaceID(task),
		Repository:    repository,
		Branch:        branch,
		ReuseExisting: true,
	})
	if err != nil {
		return agentsdk.Result{}, err
	}
	if err := ws.WriteFile(targetFile, []byte(content)); err != nil {
		return agentsdk.Result{}, err
	}

	diff, err := ws.Diff(ctx)
	if err != nil {
		return agentsdk.Result{}, err
	}
	testOutput := "not run"
	if hasGoModule(ws) {
		output, testErr := ws.Run(ctx, "go", "test", "./...")
		testOutput = output
		if testErr != nil {
			return agentsdk.Result{}, fmt.Errorf("go test failed: %w", testErr)
		}
	}

	commitSHA, err := ws.CommitAll(ctx, "Nova implementation")
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA = strings.TrimSpace(commitSHA)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "nova",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Nova updated %s and committed workspace changes.", targetFile),
		Outputs: map[string]any{
			"workspace": map[string]any{
				"path":   ws.Path,
				"branch": ws.Branch,
			},
			"changed_file": targetFile,
			"commit_sha":   commitSHA,
			"test_output":  testOutput,
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "implementation_diff",
				Name: "nova.diff",
				URI:  "memory://nova-diff/" + task.ID,
				Data: map[string]any{
					"diff":       diff,
					"commit_sha": commitSHA,
				},
			},
		},
	}, nil
}

func workspaceID(task agentsdk.Task) string {
	workspaceID, _ := task.Input["workspace_id"].(string)
	if workspaceID != "" {
		return workspaceID
	}
	return task.WorkflowID
}

func hasGoModule(ws *workspace.Workspace) bool {
	_, err := ws.ReadFile("go.mod")
	return err == nil
}
