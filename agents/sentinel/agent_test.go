package sentinel_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/agents/sentinel"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

func TestSentinelApprovesCleanDiff(t *testing.T) {
	source := createGitFixture(t, "docs/result.md", "# Result\n\nImplemented safely.\n")
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	result, err := sentinel.Agent{WorkspaceManager: manager}.Execute(context.Background(), task(source))
	if err != nil {
		t.Fatalf("execute sentinel: %v", err)
	}
	if result.Outputs["decision"] != "approved" {
		t.Fatalf("decision = %q, want approved", result.Outputs["decision"])
	}
}

func TestSentinelRequestsChangesForSecretLikeDiff(t *testing.T) {
	source := createGitFixture(t, "config.txt", "api_key=not-a-real-key\n")
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	result, err := sentinel.Agent{WorkspaceManager: manager}.Execute(context.Background(), task(source))
	if err != nil {
		t.Fatalf("execute sentinel: %v", err)
	}
	if result.Outputs["decision"] != "changes_requested" {
		t.Fatalf("decision = %q, want changes_requested", result.Outputs["decision"])
	}
}

func task(repository string) agentsdk.Task {
	return agentsdk.Task{
		ID:         "task_test",
		WorkflowID: "wf_test",
		ProjectID:  "proj_test",
		Agent:      "sentinel",
		Type:       "code.review",
		Input: map[string]any{
			"repository": repository,
			"branch":     "agent/wf_test/review",
			"base_ref":   "HEAD~1",
		},
	}
}

func createGitFixture(t *testing.T, changedPath string, changedContent string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
	run(t, dir, "git", "init", "-b", "main")
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "-c", "user.name=Test", "-c", "user.email=test@example.local", "commit", "-m", "Initial commit")
	writeFile(t, filepath.Join(dir, changedPath), changedContent)
	run(t, dir, "git", "add", ".")
	run(t, dir, "git", "-c", "user.name=Test", "-c", "user.email=test@example.local", "commit", "-m", "Change")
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
