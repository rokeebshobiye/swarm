package workspace_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"swarm/internal/workspace"
)

func TestWorkspaceCheckoutReadWriteDiffAndCommit(t *testing.T) {
	ctx := context.Background()
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	ws, err := manager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID: "wf_test",
		Repository: source,
		Branch:     "agent/wf_test/change",
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}

	content, err := ws.ReadFile("README.md")
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !strings.Contains(string(content), "Fixture") {
		t.Fatalf("unexpected readme content: %s", content)
	}

	if err := ws.WriteFile("docs/plan.md", []byte("implementation plan\n")); err != nil {
		t.Fatalf("write file: %v", err)
	}
	status, err := ws.GitStatus(ctx)
	if err != nil {
		t.Fatalf("git status: %v", err)
	}
	if !strings.Contains(status, "docs/") {
		t.Fatalf("status did not include docs/: %s", status)
	}

	commitSHA, err := ws.CommitAll(ctx, "Add implementation plan")
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if commitSHA == "" {
		t.Fatal("commit sha is empty")
	}
	diff, err := ws.DiffAgainst(ctx, "HEAD~1")
	if err != nil {
		t.Fatalf("diff against: %v", err)
	}
	if !strings.Contains(diff, "implementation plan") {
		t.Fatalf("diff did not include implementation plan: %s", diff)
	}
}

func TestWorkspaceRejectsEscapingPaths(t *testing.T) {
	ws := &workspace.Workspace{Path: t.TempDir()}
	if err := ws.WriteFile("../escape.txt", []byte("bad")); !errors.Is(err, workspace.ErrPathEscapesWorkspace) {
		t.Fatalf("error = %v, want ErrPathEscapesWorkspace", err)
	}
}

func TestWorkspaceCheckoutCanReuseExistingWorkspace(t *testing.T) {
	ctx := context.Background()
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	first, err := manager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID: "wf_reuse",
		Repository: source,
		Branch:     "agent/wf_reuse/change",
	})
	if err != nil {
		t.Fatalf("first checkout: %v", err)
	}
	if err := first.WriteFile("docs/shared.md", []byte("shared state\n")); err != nil {
		t.Fatalf("write shared file: %v", err)
	}

	second, err := manager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID:    "wf_reuse",
		Repository:    source,
		Branch:        "agent/wf_reuse/change",
		ReuseExisting: true,
	})
	if err != nil {
		t.Fatalf("second checkout: %v", err)
	}
	content, err := second.ReadFile("docs/shared.md")
	if err != nil {
		t.Fatalf("read shared file: %v", err)
	}
	if string(content) != "shared state\n" {
		t.Fatalf("content = %q, want shared state", content)
	}
}

func TestWorkspaceCheckoutRequestsGitToken(t *testing.T) {
	ctx := context.Background()
	source := createGitFixture(t)
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	calls := 0
	manager.SetGitTokenProvider(func(context.Context) (string, error) {
		calls++
		return "installation-token", nil
	})

	if _, err := manager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID: "wf_token",
		Repository: source,
	}); err != nil {
		t.Fatalf("checkout: %v", err)
	}
	if calls != 1 {
		t.Fatalf("token provider calls = %d, want 1", calls)
	}
}

func TestWorkspaceLockSerializesSameWorkflow(t *testing.T) {
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	enteredFirst := make(chan struct{})
	releaseFirst := make(chan struct{})
	enteredSecond := make(chan struct{})
	firstDone := make(chan error, 1)
	secondDone := make(chan error, 1)

	go func() {
		firstDone <- manager.WithLock("wf_lock", func() error {
			close(enteredFirst)
			<-releaseFirst
			return nil
		})
	}()

	<-enteredFirst

	go func() {
		secondDone <- manager.WithLock("wf_lock", func() error {
			close(enteredSecond)
			return nil
		})
	}()

	select {
	case <-enteredSecond:
		t.Fatal("second lock entered before first lock was released")
	case <-time.After(25 * time.Millisecond):
	}

	close(releaseFirst)

	if err := <-firstDone; err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("second lock: %v", err)
	}
}

func createGitFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), "# Fixture\n")
	run(t, dir, "git", "init", "-b", "main")
	run(t, dir, "git", "add", "README.md")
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
