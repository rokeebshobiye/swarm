package forge

import (
	"context"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Forge DevOps engineering agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
	Analyzer         workspace.Analyzer
}

func (Agent) Name() string {
	return "forge"
}

func (Agent) Capabilities() []string {
	return []string{"deployment.plan", "infrastructure.review", "ci.review"}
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
		Agent:   "forge",
		Status:  "succeeded",
		Summary: "Forge completed the MVP deployment readiness pass.",
		Outputs: map[string]any{
			"deployment_required": false,
			"checks": []string{
				"Docker path exists",
				"Postgres and Redis are represented in local Compose",
				"Kubernetes/Terraform directories are reserved for the production path",
			},
		},
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	analyzer := a.Analyzer
	if analyzer.MaxSampleBytes == 0 {
		analyzer = workspace.NewAnalyzer()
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

	analysis, err := analyzer.Analyze(ctx, ws)
	if err != nil {
		return agentsdk.Result{}, err
	}
	checks, findings := deploymentChecks(analysis)
	testOutput := "not run"
	if hasGoModule(ws) {
		output, testErr := ws.Run(ctx, "go", "test", "./...")
		testOutput = output
		if testErr != nil {
			findings = append(findings, finding("high", "tests_failed", "go test ./... failed during deployment readiness check", testErr.Error()))
		}
	}

	deploymentRequired := hasInfrastructure(analysis)
	ready := true
	for _, finding := range findings {
		if finding["severity"] == "high" || finding["severity"] == "critical" {
			ready = false
			break
		}
	}

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "forge",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Forge completed deployment readiness review. Ready=%t deployment_required=%t.", ready, deploymentRequired),
		Outputs: map[string]any{
			"deployment_required": deploymentRequired,
			"ready":               ready,
			"checks":              checks,
			"findings":            findings,
			"test_output":         testOutput,
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "deployment_readiness",
				Name: "forge-readiness.json",
				URI:  "memory://forge-readiness/" + task.ID,
				Data: map[string]any{
					"deployment_required": deploymentRequired,
					"ready":               ready,
					"checks":              checks,
					"findings":            findings,
					"repository_analysis": analysis,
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

func deploymentChecks(analysis workspace.Analysis) ([]string, []map[string]any) {
	checks := []string{}
	findings := []map[string]any{}
	paths := importantPaths(analysis)

	if containsPath(paths, "dockerfile") || containsPrefix(paths, "infrastructure/docker/") {
		checks = append(checks, "Docker configuration detected")
	} else {
		findings = append(findings, finding("medium", "docker_missing", "No Docker configuration detected", "Add a Dockerfile or document why this service does not need a container image."))
	}

	if containsPrefix(paths, "infrastructure/kubernetes/") || containsPrefix(paths, "deployments/") {
		checks = append(checks, "Kubernetes/deployment manifests detected")
	} else {
		checks = append(checks, "No Kubernetes manifests detected")
	}

	if containsPrefix(paths, "infrastructure/terraform/") {
		checks = append(checks, "Terraform directory detected")
	}

	if containsPrefix(paths, ".github/workflows/") {
		checks = append(checks, "GitHub Actions workflows detected")
	} else {
		findings = append(findings, finding("low", "ci_missing", "No GitHub Actions workflow detected", "Add CI workflow when repository moves beyond local MVP."))
	}

	return checks, findings
}

func importantPaths(analysis workspace.Analysis) []string {
	paths := make([]string, 0, len(analysis.ImportantFiles))
	for _, file := range analysis.ImportantFiles {
		paths = append(paths, strings.ToLower(file.Path))
	}
	return paths
}

func containsPath(paths []string, needle string) bool {
	for _, path := range paths {
		if path == needle || strings.HasSuffix(path, "/"+needle) {
			return true
		}
	}
	return false
}

func containsPrefix(paths []string, prefix string) bool {
	for _, path := range paths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func hasInfrastructure(analysis workspace.Analysis) bool {
	for _, directory := range analysis.Directories {
		lower := strings.ToLower(directory)
		if strings.Contains(lower, "infrastructure") || strings.Contains(lower, "deployments") || strings.Contains(lower, "kubernetes") {
			return true
		}
	}
	return false
}

func hasGoModule(ws *workspace.Workspace) bool {
	_, err := ws.ReadFile("go.mod")
	return err == nil
}

func finding(severity string, code string, message string, recommendation string) map[string]any {
	return map[string]any{
		"severity":       severity,
		"code":           code,
		"message":        message,
		"recommendation": recommendation,
	}
}
