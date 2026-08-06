package coding_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"swarm/internal/coding"
	"swarm/internal/workspace"
	"swarm/packages/llm"
	"swarm/packages/llm/fake"
)

func TestCoderGeneratesAndWritesStructuredChanges(t *testing.T) {
	manager, err := workspace.NewManager(filepath.Join(t.TempDir(), "workspaces"))
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	ws, err := manager.Checkout(context.Background(), workspace.CheckoutRequest{
		WorkflowID: "wf_coder",
		Repository: fixtureRepository(t),
	})
	if err != nil {
		t.Fatalf("checkout: %v", err)
	}
	router := llm.NewRouter([]llm.Provider{fake.Provider{
		NameValue: "fake",
		Response:  `{"summary":"build landing page","files":[{"path":"index.html","content":"<main>Hello</main>"},{"path":"styles.css","content":"main { color: red; }"}]}`,
	}}, map[llm.Capability][]llm.ModelRoute{
		llm.CapabilityCodeGeneration: {{Provider: "fake", Model: "test-coder"}},
	})

	result, err := coding.New(router).Implement(context.Background(), ws, "Create a responsive landing page", "luna", "frontend.implementation")
	if err != nil {
		t.Fatalf("implement: %v", err)
	}
	if len(result.Files) != 2 {
		t.Fatalf("files = %d, want 2", len(result.Files))
	}
	if content, err := ws.ReadFile("index.html"); err != nil || string(content) != "<main>Hello</main>" {
		t.Fatalf("index.html = %q, err = %v", content, err)
	}
}

func fixtureRepository(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := writeFixture(dir); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-b", "main"}, {"add", "README.md"}, {"-c", "user.name=Test", "-c", "user.email=test@example.local", "commit", "-m", "Initial"}} {
		command := exec.Command("git", args...)
		command.Dir = dir
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	return dir
}

func writeFixture(dir string) error {
	return writeFile(filepath.Join(dir, "README.md"), "# Fixture\n")
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
