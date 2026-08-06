package atlas_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/agents/atlas"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

func TestAtlasUsesRepositoryContextWhenProvided(t *testing.T) {
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	agent := atlas.Agent{WorkspaceManager: manager, Analyzer: workspace.NewAnalyzer()}
	result, err := agent.Execute(context.Background(), agentsdk.Task{
		ID:         "task_test",
		WorkflowID: "wf_test",
		ProjectID:  "proj_test",
		Agent:      "atlas",
		Type:       "architecture.analysis",
		Input: map[string]any{
			"requirement": "Add API endpoint for billing webhooks",
			"repository":  source,
			"branch":      "agent/wf_test/atlas",
		},
	})
	if err != nil {
		t.Fatalf("execute atlas: %v", err)
	}
	if result.Summary == "" {
		t.Fatal("summary is empty")
	}
	if len(result.Artifacts) != 1 {
		t.Fatalf("artifact count = %d, want 1", len(result.Artifacts))
	}
	if result.Outputs["repository_analysis"] == nil {
		t.Fatal("repository_analysis output is nil")
	}
	affectedModules, ok := result.Outputs["affected_modules"].([]string)
	if !ok {
		t.Fatalf("affected_modules type = %T, want []string", result.Outputs["affected_modules"])
	}
	if len(affectedModules) == 0 {
		t.Fatal("affected_modules is empty")
	}
}

func createGitFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
	writeFile(t, filepath.Join(dir, "go.mod"), "module fixture\n")
	writeFile(t, filepath.Join(dir, "internal/api/server.go"), "package api\n")
	run(t, dir, "git", "init", "-b", "main")
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "-c", "user.name=Test", "-c", "user.email=test@example.local", "commit", "-m", "Initial commit")
	return dir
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
