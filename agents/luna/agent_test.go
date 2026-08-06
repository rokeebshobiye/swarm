package luna_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/agents/luna"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

func TestLunaUpdatesFrontendFileAndCommits(t *testing.T) {
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	result, err := luna.Agent{WorkspaceManager: manager}.Execute(context.Background(), agentsdk.Task{
		ID:         "task_test",
		WorkflowID: "wf_test",
		ProjectID:  "proj_test",
		Agent:      "luna",
		Type:       "frontend.implementation",
		Input: map[string]any{
			"repository": source,
			"branch":     "agent/wf_test/luna",
			"ui_file":    "frontend/components/BillingWebhookPanel.tsx",
			"ui_content": "export function BillingWebhookPanel() { return <div>Billing webhook status</div>; }\n",
		},
	})
	if err != nil {
		t.Fatalf("execute luna: %v", err)
	}
	if result.Outputs["commit_sha"] == "" {
		t.Fatal("commit_sha is empty")
	}
	if len(result.Artifacts) != 1 {
		t.Fatalf("artifact count = %d, want 1", len(result.Artifacts))
	}
	if result.Artifacts[0].Type != "frontend_implementation" {
		t.Fatalf("artifact type = %q, want frontend_implementation", result.Artifacts[0].Type)
	}
}

func createGitFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
	writeFile(t, filepath.Join(dir, "package.json"), `{"scripts":{}}`+"\n")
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
