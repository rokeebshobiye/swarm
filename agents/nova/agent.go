package nova

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"swarm/internal/coding"
	"swarm/internal/tools"
	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
	githubclient "swarm/packages/github-client"
)

// Agent represents the Nova backend engineering agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
	ToolGateway      *tools.Gateway
	Coder            *coding.Coder
}

func (Agent) Name() string {
	return "nova"
}

func (Agent) Capabilities() []string {
	return []string{"backend.implementation"}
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
		Agent:   "nova",
		Status:  "succeeded",
		Summary: "Nova placeholder completed. Real repository editing will be added after the orchestration spine is stable.",
	}, nil
}

func (a Agent) executeWithWorkspace(ctx context.Context, task agentsdk.Task, repository string, branch string) (agentsdk.Result, error) {
	requirement, _ := task.Input["requirement"].(string)

	ws, err := a.WorkspaceManager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID:    workspaceID(task),
		Repository:    repository,
		Branch:        branch,
		ReuseExisting: true,
	})
	if err != nil {
		return agentsdk.Result{}, err
	}
	var changes []coding.Change
	var generated coding.Result
	if a.Coder != nil {
		var generateErr error
		generated, generateErr = a.Coder.Implement(ctx, ws, requirement, "nova", task.Type)
		if generateErr != nil {
			return agentsdk.Result{}, generateErr
		}
		changes = generated.Files
	} else {
		targetFile, _ := task.Input["target_file"].(string)
		if targetFile == "" {
			targetFile = "docs/nova-implementation.md"
		}
		content, _ := task.Input["content"].(string)
		if content == "" {
			content = fmt.Sprintf("# Nova Implementation Notes\n\nRequirement:\n\n%s\n\nStatus: deterministic MVP implementation pass completed.\n", requirement)
		}
		if err := ws.WriteFile(targetFile, []byte(content)); err != nil {
			return agentsdk.Result{}, err
		}
		changes = []coding.Change{{Path: targetFile, Content: content}}
	}
	if err := validateChanges(requirement, changes); err != nil {
		return agentsdk.Result{}, err
	}

	diff, err := ws.Diff(ctx)
	if err != nil {
		return agentsdk.Result{}, err
	}
	testOutput := "not run"
	if hasGoModule(ws) {
		output, testErr := ws.Run(ctx, "go", "test", "./...")
		testOutput = output
		if testErr != nil {
			return agentsdk.Result{}, fmt.Errorf("go test failed: %w", testErr)
		}
	}

	commitSHA, err := ws.CommitAll(ctx, "Nova implementation")
	if err != nil {
		return agentsdk.Result{}, err
	}
	commitSHA = strings.TrimSpace(commitSHA)

	outputs := map[string]any{
		"workspace": map[string]any{
			"path":   ws.Path,
			"branch": ws.Branch,
		},
		"changed_files": changePaths(changes),
		"commit_sha":    commitSHA,
		"test_output":   testOutput,
		"skills":        generated.Skills,
		"bundle_hash":   generated.BundleHash,
	}
	artifacts := []agentsdk.Artifact{
		{
			Type: "implementation_diff",
			Name: "nova.diff",
			URI:  "memory://nova-diff/" + task.ID,
			Data: map[string]any{
				"diff":       diff,
				"commit_sha": commitSHA,
			},
		},
	}

	if a.ToolGateway != nil {
		pr, published, err := a.publishPullRequest(ctx, task, changes)
		if err != nil {
			return agentsdk.Result{}, err
		}
		if published {
			outputs["pull_request"] = pr
			artifacts = append(artifacts, agentsdk.Artifact{
				Type: "pull_request",
				Name: "nova-pr.json",
				URI:  "github://pull-request/" + task.ID,
				Data: map[string]any{
					"number": pr.Number,
					"url":    pr.URL,
					"head":   pr.Head,
					"base":   pr.Base,
				},
			})
		}
	}

	return agentsdk.Result{
		TaskID:    task.ID,
		Agent:     "nova",
		Status:    "succeeded",
		Summary:   fmt.Sprintf("Nova updated %d repository file(s) and committed workspace changes.", len(changes)),
		Outputs:   outputs,
		Artifacts: artifacts,
	}, nil
}

func (a Agent) publishPullRequest(ctx context.Context, task agentsdk.Task, changes []coding.Change) (githubclient.PullRequest, bool, error) {
	repository, ok := repositoryRef(task)
	if !ok {
		return githubclient.PullRequest{}, false, nil
	}
	branch, _ := task.Input["branch"].(string)
	if branch == "" {
		branch = "agent/" + task.WorkflowID + "/nova"
	}
	base, _ := task.Input["base_branch"].(string)
	if base == "" {
		base, _ = task.Input["base_ref"].(string)
	}
	if base == "" || strings.HasPrefix(base, "origin/") {
		base = "main"
	}

	invocation := tools.InvocationContext{
		WorkflowID:   task.WorkflowID,
		TaskID:       task.ID,
		Agent:        task.Agent,
		AllowedTools: allowedTools(task.AllowedTools),
	}
	if _, err := a.ToolGateway.CreateBranch(ctx, invocation, githubclient.CreateBranchRequest{
		Repository: repository,
		BaseBranch: base,
		NewBranch:  branch,
	}); err != nil {
		return githubclient.PullRequest{}, false, err
	}
	files := make([]githubclient.CommitFile, 0, len(changes))
	for _, change := range changes {
		files = append(files, githubclient.CommitFile{Path: change.Path, Content: change.Content})
	}
	if _, err := a.ToolGateway.CreateCommit(ctx, invocation, githubclient.CreateCommitRequest{
		Repository: repository,
		Branch:     branch,
		Message:    "Nova implementation",
		Files:      files,
	}); err != nil {
		return githubclient.PullRequest{}, false, err
	}
	pr, err := a.ToolGateway.CreatePullRequest(ctx, invocation, githubclient.CreatePullRequestRequest{
		Repository: repository,
		Title:      pullRequestTitle(task),
		Body:       pullRequestBody(task),
		Head:       branch,
		Base:       base,
	})
	if err != nil {
		return githubclient.PullRequest{}, false, err
	}
	return pr, true, nil
}

func changePaths(changes []coding.Change) []string {
	paths := make([]string, 0, len(changes))
	for _, change := range changes {
		paths = append(paths, change.Path)
	}
	return paths
}

func validateChanges(requirement string, changes []coding.Change) error {
	if len(changes) == 0 {
		return fmt.Errorf("implementation produced no files")
	}
	frontend := strings.Contains(strings.ToLower(requirement), "landing page") ||
		strings.Contains(strings.ToLower(requirement), "frontend") ||
		strings.Contains(strings.ToLower(requirement), "responsive") ||
		strings.Contains(strings.ToLower(requirement), "ui")
	if !frontend {
		return nil
	}
	for _, change := range changes {
		lower := strings.ToLower(change.Path)
		if strings.HasSuffix(lower, ".html") || strings.HasSuffix(lower, ".css") || strings.HasSuffix(lower, ".js") || strings.HasSuffix(lower, ".jsx") || strings.HasSuffix(lower, ".ts") || strings.HasSuffix(lower, ".tsx") || strings.HasSuffix(lower, ".vue") || strings.HasSuffix(lower, ".svelte") {
			return nil
		}
	}
	return fmt.Errorf("frontend implementation changed documentation only; refusing to publish PR")
}

func repositoryRef(task agentsdk.Task) (githubclient.RepositoryRef, bool) {
	owner, _ := task.Input["github_owner"].(string)
	name, _ := task.Input["github_repository"].(string)
	if owner != "" && name != "" {
		return githubclient.RepositoryRef{Owner: owner, Name: name}, true
	}
	fullName, _ := task.Input["repository_full_name"].(string)
	if fullName != "" {
		parts := strings.Split(strings.Trim(fullName, "/"), "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return githubclient.RepositoryRef{Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}, true
		}
	}
	repository, _ := task.Input["repository"].(string)
	if parsed, err := url.Parse(repository); err == nil && strings.Contains(parsed.Host, "github.com") {
		parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(parts) >= 2 {
			return githubclient.RepositoryRef{Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}, true
		}
	}
	if strings.HasPrefix(repository, "git@github.com:") {
		fullName := strings.TrimPrefix(repository, "git@github.com:")
		parts := strings.Split(strings.Trim(fullName, "/"), "/")
		if len(parts) == 2 {
			return githubclient.RepositoryRef{Owner: parts[0], Name: strings.TrimSuffix(parts[1], ".git")}, true
		}
	}
	return githubclient.RepositoryRef{}, false
}

func allowedTools(values []string) []tools.ToolName {
	result := make([]tools.ToolName, 0, len(values))
	for _, value := range values {
		result = append(result, tools.ToolName(value))
	}
	return result
}

func pullRequestTitle(task agentsdk.Task) string {
	title, _ := task.Input["pr_title"].(string)
	if title != "" {
		return title
	}
	issueNumber, _ := task.Input["issue_number"].(float64)
	if issueNumber > 0 {
		return fmt.Sprintf("Implement issue #%.0f", issueNumber)
	}
	if issueNumber, ok := task.Input["issue_number"].(int); ok && issueNumber > 0 {
		return fmt.Sprintf("Implement issue #%d", issueNumber)
	}
	return "Nova implementation"
}

func pullRequestBody(task agentsdk.Task) string {
	body, _ := task.Input["pr_body"].(string)
	if body != "" {
		return body
	}
	requirement, _ := task.Input["requirement"].(string)
	issueURL, _ := task.Input["issue_url"].(string)
	lines := []string{"Automated implementation prepared by Nova.", ""}
	if strings.TrimSpace(requirement) != "" {
		lines = append(lines, "Requirement:", "", requirement, "")
	}
	if issueURL != "" {
		lines = append(lines, "Source issue: "+issueURL)
	}
	return strings.Join(lines, "\n")
}

func workspaceID(task agentsdk.Task) string {
	workspaceID, _ := task.Input["workspace_id"].(string)
	if workspaceID != "" {
		return workspaceID
	}
	return task.WorkflowID
}

func hasGoModule(ws *workspace.Workspace) bool {
	_, err := ws.ReadFile("go.mod")
	return err == nil
}
