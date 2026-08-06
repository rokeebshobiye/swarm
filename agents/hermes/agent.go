package hermes

import (
	"context"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Hermes documentation engineering agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
}

func (Agent) Name() string {
	return "hermes"
}

func (Agent) Capabilities() []string {
	return []string{"documentation.update", "changelog.generate", "adr.update"}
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
		Agent:   "hermes",
		Status:  "succeeded",
		Summary: "Hermes completed the MVP documentation pass.",
		Outputs: map[string]any{
			"documents": []string{
				"README.md",
				"docs/architecture/overview.md",
				"docs/workflows/issue-to-pr.md",
			},
			"notes": "Documentation agent is wired into the lifecycle; repository-editing behavior will be added in the next implementation layer.",
		},
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	targetFile, _ := task.Input["docs_file"].(string)
	if targetFile == "" {
		targetFile = "docs/agent-platform-updates.md"
	}
	requirement, _ := task.Input["requirement"].(string)
	content, _ := task.Input["docs_content"].(string)
	if content == "" {
		content = defaultDocumentation(requirement)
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

	existing, _ := ws.ReadFile(targetFile)
	nextContent := mergeDocumentation(string(existing), content)
	if err := ws.WriteFile(targetFile, []byte(nextContent)); err != nil {
		return agentsdk.Result{}, err
	}
	diff, err := ws.Diff(ctx)
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA, err := ws.CommitAll(ctx, "Hermes documentation update")
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA = strings.TrimSpace(commitSHA)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "hermes",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Hermes updated documentation file %s.", targetFile),
		Outputs: map[string]any{
			"documents":  []string{targetFile},
			"commit_sha": commitSHA,
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "documentation_update",
				Name: "hermes-docs.diff",
				URI:  "memory://hermes-docs/" + task.ID,
				Data: map[string]any{
					"diff":       diff,
					"commit_sha": commitSHA,
					"file":       targetFile,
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

func defaultDocumentation(requirement string) string {
	if strings.TrimSpace(requirement) == "" {
		requirement = "No requirement provided."
	}
	return fmt.Sprintf("## Implementation Update\n\nRequirement:\n\n%s\n\nDocumentation status: updated by Hermes MVP documentation workflow.\n", requirement)
}

func mergeDocumentation(existing string, addition string) string {
	existing = strings.TrimRight(existing, "\n")
	addition = strings.TrimSpace(addition)
	if existing == "" {
		return addition + "\n"
	}
	return existing + "\n\n" + addition + "\n"
}
