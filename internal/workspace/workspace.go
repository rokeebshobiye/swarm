package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrPathEscapesWorkspace = errors.New("path escapes workspace")
	ErrCommandFailed        = errors.New("workspace command failed")
)

type Manager struct {
	root         string
	locksMu      sync.Mutex
	locks        map[string]*sync.Mutex
	tokenMu      sync.RWMutex
	gitTokenFunc TokenProvider
}

// TokenProvider returns a short-lived token used by git when cloning a private
// repository into a workflow workspace.
type TokenProvider func(context.Context) (string, error)

func NewManager(root string) (*Manager, error) {
	if root == "" {
		return nil, errors.New("workspace root is required")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absoluteRoot, 0o755); err != nil {
		return nil, err
	}
	return &Manager{root: absoluteRoot, locks: map[string]*sync.Mutex{}}, nil
}

func (m *Manager) Root() string {
	return m.root
}

func (m *Manager) SetGitTokenProvider(provider TokenProvider) {
	m.tokenMu.Lock()
	defer m.tokenMu.Unlock()
	m.gitTokenFunc = provider
}

func (m *Manager) WithLock(workflowID string, fn func() error) error {
	if strings.TrimSpace(workflowID) == "" {
		return errors.New("workflow_id is required")
	}
	lock := m.lockFor(workflowID)
	lock.Lock()
	defer lock.Unlock()
	return fn()
}

func (m *Manager) lockFor(workflowID string) *sync.Mutex {
	key := sanitizeName(workflowID)
	m.locksMu.Lock()
	defer m.locksMu.Unlock()

	lock, ok := m.locks[key]
	if !ok {
		lock = &sync.Mutex{}
		m.locks[key] = lock
	}
	return lock
}

type CheckoutRequest struct {
	WorkflowID    string `json:"workflow_id"`
	Repository    string `json:"repository"`
	Branch        string `json:"branch,omitempty"`
	ReuseExisting bool   `json:"reuse_existing,omitempty"`
}

type Workspace struct {
	Path       string `json:"path"`
	WorkflowID string `json:"workflow_id"`
	Repository string `json:"repository"`
	Branch     string `json:"branch,omitempty"`
}

func (m *Manager) Checkout(ctx context.Context, request CheckoutRequest) (*Workspace, error) {
	if strings.TrimSpace(request.WorkflowID) == "" {
		return nil, errors.New("workflow_id is required")
	}
	if strings.TrimSpace(request.Repository) == "" {
		return nil, errors.New("repository is required")
	}

	target := filepath.Join(m.root, sanitizeName(request.WorkflowID))
	if request.ReuseExisting {
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			return &Workspace{
				Path:       target,
				WorkflowID: request.WorkflowID,
				Repository: request.Repository,
				Branch:     request.Branch,
			}, nil
		}
	}
	if err := os.RemoveAll(target); err != nil {
		return nil, err
	}

	var env []string
	m.tokenMu.RLock()
	provider := m.gitTokenFunc
	m.tokenMu.RUnlock()
	if provider != nil {
		token, err := provider(ctx)
		if err != nil {
			return nil, fmt.Errorf("get git token: %w", err)
		}
		env = []string{"GITHUB_APP_INSTALLATION_TOKEN=" + token}
	}
	if _, err := runCommandWithEnv(ctx, m.root, env, "git", "clone", request.Repository, target); err != nil {
		return nil, err
	}
	if request.Branch != "" {
		if _, err := runCommand(ctx, target, "git", "checkout", "-B", request.Branch); err != nil {
			return nil, err
		}
	}

	return &Workspace{
		Path:       target,
		WorkflowID: request.WorkflowID,
		Repository: request.Repository,
		Branch:     request.Branch,
	}, nil
}

func (w *Workspace) ReadFile(relativePath string) ([]byte, error) {
	path, err := w.resolve(relativePath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (w *Workspace) Snapshot() (string, error) {
	var builder strings.Builder
	files := 0
	err := filepath.WalkDir(w.Path, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" || entry.Name() == "node_modules" || entry.Name() == "dist" || entry.Name() == "build" {
				return filepath.SkipDir
			}
			return nil
		}
		if files >= 80 || builder.Len() >= 120000 {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(content, 0) >= 0 {
			return nil
		}
		relative, err := filepath.Rel(w.Path, path)
		if err != nil {
			return err
		}
		builder.WriteString("\n--- ")
		builder.WriteString(filepath.ToSlash(relative))
		builder.WriteString(" ---\n")
		builder.Write(content)
		builder.WriteByte('\n')
		files++
		return nil
	})
	return builder.String(), err
}

func (w *Workspace) WriteFile(relativePath string, content []byte) error {
	path, err := w.resolve(relativePath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func (w *Workspace) GitStatus(ctx context.Context) (string, error) {
	return runCommand(ctx, w.Path, "git", "status", "--short")
}

func (w *Workspace) Diff(ctx context.Context) (string, error) {
	return runCommand(ctx, w.Path, "git", "diff", "--")
}

func (w *Workspace) DiffAgainst(ctx context.Context, baseRef string) (string, error) {
	if strings.TrimSpace(baseRef) == "" {
		baseRef = "HEAD~1"
	}
	return runCommand(ctx, w.Path, "git", "diff", baseRef, "--")
}

func (w *Workspace) CommitAll(ctx context.Context, message string) (string, error) {
	if strings.TrimSpace(message) == "" {
		return "", errors.New("commit message is required")
	}
	if _, err := runCommand(ctx, w.Path, "git", "add", "--all"); err != nil {
		return "", err
	}
	if _, err := runCommand(ctx, w.Path, "git", "-c", "user.name=Swarm", "-c", "user.email=agent-platform@example.local", "commit", "-m", message); err != nil {
		return "", err
	}
	return runCommand(ctx, w.Path, "git", "rev-parse", "HEAD")
}

func (w *Workspace) Run(ctx context.Context, command string, args ...string) (string, error) {
	if strings.Contains(command, string(os.PathSeparator)) {
		return "", errors.New("command must be executable name, not path")
	}
	return runCommand(ctx, w.Path, command, args...)
}

func (w *Workspace) resolve(relativePath string) (string, error) {
	if filepath.IsAbs(relativePath) {
		return "", ErrPathEscapesWorkspace
	}
	cleaned := filepath.Clean(relativePath)
	if cleaned == "." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) || cleaned == ".." {
		return "", ErrPathEscapesWorkspace
	}
	fullPath := filepath.Join(w.Path, cleaned)
	relativeToRoot, err := filepath.Rel(w.Path, fullPath)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(relativeToRoot, "..") {
		return "", ErrPathEscapesWorkspace
	}
	return fullPath, nil
}

func runCommand(ctx context.Context, dir string, command string, args ...string) (string, error) {
	return runCommandWithEnv(ctx, dir, nil, command, args...)
}

func runCommandWithEnv(ctx context.Context, dir string, extraEnv []string, command string, args ...string) (string, error) {
	commandCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(commandCtx, command, args...)
	cmd.Dir = dir
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	output, err := cmd.CombinedOutput()
	text := string(output)
	if err != nil {
		return text, fmt.Errorf("%w: %s %s: %s", ErrCommandFailed, command, strings.Join(args, " "), text)
	}
	return strings.TrimSpace(text), nil
}

func sanitizeName(value string) string {
	replacer := strings.NewReplacer("/", "-", "\\", "-", ":", "-", " ", "-")
	return replacer.Replace(value)
}
