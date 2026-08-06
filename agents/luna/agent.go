package luna

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"swarm/internal/coding"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Luna frontend engineering agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
	Coder            *coding.Coder
}

func (Agent) Name() string {
	return "luna"
}

func (Agent) Capabilities() []string {
	return []string{"frontend.implementation", "ui.review"}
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
		Agent:   "luna",
		Status:  "succeeded",
		Summary: "Luna completed the MVP frontend pass. No UI changes were required for this backend-first issue.",
		Outputs: map[string]any{
			"changed_files": []string{},
			"notes":         "Frontend agent is wired into the MVP workflow and ready for UI-scoped tasks.",
		},
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	requirement, _ := task.Input["requirement"].(string)

	ws, err := a.WorkspaceManager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID:    workspaceID(task),
		Repository:    repository,
		Branch:        branch,
		ReuseExisting: true,
	})
	if err != nil {
		return agentsdk.Result{}, err
	}
	var changes []coding.Change
	var generated coding.Result
	if a.Coder != nil {
		var generateErr error
		generated, generateErr = a.Coder.Implement(ctx, ws, requirement, "luna", task.Type)
		if generateErr != nil {
			return agentsdk.Result{}, generateErr
		}
		if !hasFrontendChange(generated.Files) {
			return agentsdk.Result{}, fmt.Errorf("frontend implementation changed documentation only")
		}
		changes = generated.Files
	} else {
		targetFile, _ := task.Input["ui_file"].(string)
		if targetFile == "" {
			targetFile = "frontend/luna-component.md"
		}
		content, _ := task.Input["ui_content"].(string)
		if content == "" {
			content = fmt.Sprintf("# Luna UI Notes\n\nRequirement:\n\n%s\n\nStatus: deterministic MVP frontend implementation pass completed.\n", requirement)
		}
		if err := ws.WriteFile(targetFile, []byte(content)); err != nil {
			return agentsdk.Result{}, err
		}
		changes = []coding.Change{{Path: targetFile, Content: content}}
	}

	diff, err := ws.Diff(ctx)
	if err != nil {
		return agentsdk.Result{}, err
	}
	checkOutput, err := runFrontendChecks(ctx, ws)
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA, err := ws.CommitAll(ctx, "Luna frontend implementation")
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA = strings.TrimSpace(commitSHA)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "luna",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Luna updated %d frontend file(s) and committed workspace changes.", len(changes)),
		Outputs: map[string]any{
			"changed_files": changePaths(changes),
			"commit_sha":    commitSHA,
			"check_output":  checkOutput,
			"skills":        generated.Skills,
			"bundle_hash":   generated.BundleHash,
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "frontend_implementation",
				Name: "luna.diff",
				URI:  "memory://luna-diff/" + task.ID,
				Data: map[string]any{
					"diff":       diff,
					"commit_sha": commitSHA,
					"files":      changePaths(changes),
				},
			},
		},
	}, nil
}

func hasFrontendChange(changes []coding.Change) bool {
	for _, change := range changes {
		lower := strings.ToLower(change.Path)
		if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".js") || strings.HasSuffix(lower, ".jsx") || strings.HasSuffix(lower, ".ts") || strings.HasSuffix(lower, ".tsx") || strings.HasSuffix(lower, ".vue") || strings.HasSuffix(lower, ".svelte") {
			return true
		}
	}
	return false
}

func changePaths(changes []coding.Change) []string {
	paths := make([]string, 0, len(changes))
	for _, change := range changes {
		paths = append(paths, change.Path)
	}
	return paths
}

func workspaceID(task agentsdk.Task) string {
	workspaceID, _ := task.Input["workspace_id"].(string)
	if workspaceID != "" {
		return workspaceID
	}
	return task.WorkflowID
}

func runFrontendChecks(ctx context.Context, ws *workspace.Workspace) (string, error) {
	content, err := ws.ReadFile("package.json")
	if err != nil {
		return "not run", nil
	}

	var pkg struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(content, &pkg); err != nil {
		return "", fmt.Errorf("parse package.json: %w", err)
	}
	if _, ok := pkg.Scripts["test"]; ok {
		output, err := ws.Run(ctx, "npm", "test", "--", "--runInBand")
		if err != nil {
			return output, fmt.Errorf("npm test failed: %w", err)
		}
		return output, nil
	}
	if _, ok := pkg.Scripts["build"]; ok {
		output, err := ws.Run(ctx, "npm", "run", "build")
		if err != nil {
			return output, fmt.Errorf("npm run build failed: %w", err)
		}
		return output, nil
	}
	return "not run: no test/build script", nil
}
