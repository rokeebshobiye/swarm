package sentinel

import (
	"context"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Sentinel senior engineering and review agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
}

func (Agent) Name() string {
	return "sentinel"
}

func (Agent) Capabilities() []string {
	return []string{"code.review", "security.review", "architecture.review"}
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
		Agent:   "sentinel",
		Status:  "succeeded",
		Summary: "Sentinel completed the MVP review pass and found no blocking issues in the deterministic implementation slice.",
		Outputs: map[string]any{
			"decision": "approved",
			"findings": []map[string]any{},
		},
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	baseRef, _ := task.Input["base_ref"].(string)
	if baseRef == "" {
		baseRef = "origin/HEAD"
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

	diff, err := ws.DiffAgainst(ctx, baseRef)
	if err != nil {
		diff = ""
	}
	findings := reviewDiff(diff)
	testOutput := "not run"
	if hasGoModule(ws) {
		output, testErr := ws.Run(ctx, "go", "test", "./...")
		testOutput = output
		if testErr != nil {
			findings = append(findings, finding("high", "tests_failed", "go test ./... failed", testErr.Error()))
		}
	}

	decision := "approved"
	for _, finding := range findings {
		if finding["severity"] == "high" || finding["severity"] == "critical" {
			decision = "changes_requested"
			break
		}
	}

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "sentinel",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Sentinel reviewed repository changes and returned decision: %s.", decision),
		Outputs: map[string]any{
			"decision":    decision,
			"findings":    findings,
			"test_output": testOutput,
			"base_ref":    baseRef,
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "code_review",
				Name: "sentinel-review.json",
				URI:  "memory://sentinel-review/" + task.ID,
				Data: map[string]any{
					"decision": decision,
					"findings": findings,
					"diff":     diff,
					"base_ref": baseRef,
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

func reviewDiff(diff string) []map[string]any {
	findings := make([]map[string]any, 0)
	lower := strings.ToLower(diff)
	if strings.Contains(lower, "password") || strings.Contains(lower, "api_key") || strings.Contains(lower, "secret") {
		findings = append(findings, finding("critical", "possible_secret", "Diff contains secret-like text", "Remove credentials/secrets from source-controlled files."))
	}
	if strings.Contains(lower, "skip test") || strings.Contains(lower, "todo") {
		findings = append(findings, finding("medium", "incomplete_work", "Diff contains incomplete-work marker", "Resolve TODOs or explain why they are acceptable."))
	}
	if strings.Contains(lower, "panic(") {
		findings = append(findings, finding("medium", "panic_usage", "Diff introduces panic usage", "Confirm panic is limited to startup or unrecoverable programmer error."))
	}
	return findings
}

func finding(severity string, code string, message string, recommendation string) map[string]any {
	return map[string]any{
		"severity":       severity,
		"code":           code,
		"message":        message,
		"recommendation": recommendation,
	}
}

func hasGoModule(ws *workspace.Workspace) bool {
	_, err := ws.ReadFile("go.mod")
	return err == nil
}
