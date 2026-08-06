package forge_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/agents/forge"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

func TestForgeReviewsDeploymentReadiness(t *testing.T) {
	source := createGitFixture(t, true, true)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	result, err := forge.Agent{WorkspaceManager: manager, Analyzer: workspace.NewAnalyzer()}.Execute(context.Background(), task(source))
	if err != nil {
		t.Fatalf("execute forge: %v", err)
	}
	if result.Outputs["deployment_required"] != true {
		t.Fatalf("deployment_required = %v, want true", result.Outputs["deployment_required"])
	}
	if len(result.Artifacts) != 1 {
		t.Fatalf("artifact count = %d, want 1", len(result.Artifacts))
	}
	if result.Artifacts[0].Type != "deployment_readiness" {
		t.Fatalf("artifact type = %q, want deployment_readiness", result.Artifacts[0].Type)
	}
}

func TestForgeFlagsMissingCI(t *testing.T) {
	source := createGitFixture(t, true, false)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	result, err := forge.Agent{WorkspaceManager: manager, Analyzer: workspace.NewAnalyzer()}.Execute(context.Background(), task(source))
	if err != nil {
		t.Fatalf("execute forge: %v", err)
	}
	findings, ok := result.Outputs["findings"].([]map[string]any)
	if !ok {
		t.Fatalf("findings type = %T, want []map[string]any", result.Outputs["findings"])
	}
	if !hasFinding(findings, "ci_missing") {
		t.Fatal("expected ci_missing finding")
	}
}

func task(repository string) agentsdk.Task {
	return agentsdk.Task{
		ID:         "task_test",
		WorkflowID: "wf_test",
		ProjectID:  "proj_test",
		Agent:      "forge",
		Type:       "deployment.plan",
		Input: map[string]any{
			"repository": repository,
			"branch":     "agent/wf_test/forge",
		},
	}
}

func createGitFixture(t *testing.T, withInfra bool, withCI bool) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
	if withInfra {
		writeFile(t, filepath.Join(dir, "infrastructure/docker/Dockerfile.api"), "FROM scratch\n")
		writeFile(t, filepath.Join(dir, "infrastructure/kubernetes/deployment.yaml"), "apiVersion: apps/v1\nkind: Deployment\n")
		writeFile(t, filepath.Join(dir, "infrastructure/terraform/main.tf"), "terraform {}\n")
	}
	if withCI {
		writeFile(t, filepath.Join(dir, ".github/workflows/ci.yml"), "name: ci\n")
	}
	run(t, dir, "git", "init", "-b", "main")
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "-c", "user.name=Test", "-c", "user.email=test@example.local", "commit", "-m", "Initial commit")
	return dir
}

func hasFinding(findings []map[string]any, code string) bool {
	for _, finding := range findings {
		if finding["code"] == code {
			return true
		}
	}
	return false
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func run(t *testing.T, dir string, command string, args ...string) {
	t.Helper()
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("run %s %v: %v\n%s", command, args, err, string(output))
	}
}
