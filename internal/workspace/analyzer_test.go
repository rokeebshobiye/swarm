package workspace_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"swarm/internal/workspace"
)

func TestAnalyzerSummarizesWorkspace(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "# Service\n")
	writeFile(t, filepath.Join(root, "go.mod"), "module example\n")
	writeFile(t, filepath.Join(root, "cmd/api/main.go"), "package main\n")
	writeFile(t, filepath.Join(root, "docs/architecture.md"), "# Architecture\n")
	writeFile(t, filepath.Join(root, "node_modules/pkg/index.js"), "ignored\n")

	ws := &workspace.Workspace{Path: root}
	analysis, err := workspace.NewAnalyzer().Analyze(context.Background(), ws)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}

	if analysis.Languages["Go"] != 2 {
		t.Fatalf("go language count = %d, want 2", analysis.Languages["Go"])
	}
	if analysis.Languages["Markdown"] != 2 {
		t.Fatalf("markdown count = %d, want 2", analysis.Languages["Markdown"])
	}
	if hasImportantFile(analysis.ImportantFiles, "node_modules/pkg/index.js") {
		t.Fatal("node_modules file should be ignored")
	}
	if !hasImportantFile(analysis.ImportantFiles, "README.md") {
		t.Fatal("README.md should be important")
	}
}

func TestAnalyzerSkipsBinarySamples(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte{'a', 0, 'b'}, 0o644); err != nil {
		t.Fatalf("write binary file: %v", err)
	}
	ws := &workspace.Workspace{Path: root}
	analysis, err := workspace.NewAnalyzer().Analyze(context.Background(), ws)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if len(analysis.ImportantFiles) != 1 {
		t.Fatalf("important files = %d, want 1", len(analysis.ImportantFiles))
	}
	if analysis.ImportantFiles[0].Sample != "" {
		t.Fatalf("binary sample = %q, want empty", analysis.ImportantFiles[0].Sample)
	}
}

func hasImportantFile(files []workspace.FileSummary, path string) bool {
	for _, file := range files {
		if file.Path == path {
			return true
		}
	}
	return false
}
