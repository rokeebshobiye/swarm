package nova_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/agents/nova"
	"swarm/internal/tools"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
	githubfake "swarm/packages/github-client/fake"
)

func TestNovaEditsWorkspaceAndCommits(t *testing.T) {
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}

	agent := nova.Agent{WorkspaceManager: manager}
	result, err := agent.Execute(context.Background(), agentsdk.Task{
		ID:         "task_test",
		WorkflowID: "wf_test",
		ProjectID:  "proj_test",
		Agent:      "nova",
		Type:       "backend.implementation",
		Input: map[string]any{
			"repository":  source,
			"branch":      "agent/wf_test/nova",
			"target_file": "docs/result.md",
			"content":     "# Result\n\nImplemented by Nova.\n",
		},
	})
	if err != nil {
		t.Fatalf("execute nova: %v", err)
	}
	if result.Outputs["commit_sha"] == "" {
		t.Fatal("commit_sha is empty")
	}
	if len(result.Artifacts) != 1 {
		t.Fatalf("artifact count = %d, want 1", len(result.Artifacts))
	}
	if result.Artifacts[0].Type != "implementation_diff" {
		t.Fatalf("artifact type = %q, want implementation_diff", result.Artifacts[0].Type)
	}
}

func TestNovaPublishesPullRequestThroughToolGateway(t *testing.T) {
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new workspace manager: %v", err)
	}
	gateway := tools.NewGateway(githubfake.NewClient(), tools.NewAuditLog())

	agent := nova.Agent{WorkspaceManager: manager, ToolGateway: gateway}
	result, err := agent.Execute(context.Background(), agentsdk.Task{
		ID:         "task_pr",
		WorkflowID: "wf_pr",
		ProjectID:  "proj_test",
		Agent:      "nova",
		Type:       "backend.implementation",
		AllowedTools: []string{
			"github.create_branch",
			"github.create_commit",
			"github.open_pr",
		},
		Input: map[string]any{
			"repository":           source,
			"repository_full_name": "stacklab/swarm",
			"branch":               "agent/wf_pr/nova",
			"base_branch":          "main",
			"issue_number":         44,
			"target_file":          "docs/result.md",
			"content":              "# Result\n\nImplemented by Nova.\n",
		},
	})
	if err != nil {
		t.Fatalf("execute nova: %v", err)
	}
	if result.Outputs["pull_request"] == nil {
		t.Fatal("pull_request output is missing")
	}
	if len(result.Artifacts) != 2 {
		t.Fatalf("artifact count = %d, want 2", len(result.Artifacts))
	}
	if result.Artifacts[1].Type != "pull_request" {
		t.Fatalf("artifact type = %q, want pull_request", result.Artifacts[1].Type)
	}

	events := gateway.AuditEvents()
	if len(events) != 3 {
		t.Fatalf("audit event count = %d, want 3", len(events))
	}
	if events[0].Tool != "github.create_branch" || events[1].Tool != "github.create_commit" || events[2].Tool != "github.open_pr" {
		t.Fatalf("unexpected audited tools: %+v", events)
	}
}

func createGitFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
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
