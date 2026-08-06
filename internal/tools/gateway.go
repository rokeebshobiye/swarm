package tools

import (
	"context"
	"errors"
	"fmt"
	"time"

	githubclient "swarm/packages/github-client"
)

type ToolName string

const (
	ToolGitHubRead         ToolName = "github.read"
	ToolGitHubCreateBranch ToolName = "github.create_branch"
	ToolGitHubCreateCommit ToolName = "github.create_commit"
	ToolGitHubOpenPR       ToolName = "github.open_pr"
	ToolGitHubComment      ToolName = "github.comment"
)

var ErrToolNotAllowed = errors.New("tool not allowed")

type Gateway struct {
	github githubclient.Client
	audit  *AuditLog
}

func NewGateway(github githubclient.Client, audit *AuditLog) *Gateway {
	if audit == nil {
		audit = NewAuditLog()
	}
	return &Gateway{github: github, audit: audit}
}

func (g *Gateway) AuditEvents() []AuditEvent {
	return g.audit.List()
}

type InvocationContext struct {
	WorkflowID   string     `json:"workflow_id"`
	TaskID       string     `json:"task_id"`
	Agent        string     `json:"agent"`
	AllowedTools []ToolName `json:"allowed_tools"`
}

func (g *Gateway) GetRepository(ctx context.Context, invocation InvocationContext, request githubclient.RepositoryRef) (githubclient.Repository, error) {
	if err := invocation.allows(ToolGitHubRead); err != nil {
		g.record(invocation, ToolGitHubRead, "denied", map[string]any{"repository": request}, nil, err)
		return githubclient.Repository{}, err
	}
	response, err := g.github.GetRepository(ctx, request)
	g.record(invocation, ToolGitHubRead, statusFor(err), map[string]any{"repository": request}, response, err)
	return response, err
}

func (g *Gateway) CreateBranch(ctx context.Context, invocation InvocationContext, request githubclient.CreateBranchRequest) (githubclient.BranchRef, error) {
	if err := invocation.allows(ToolGitHubCreateBranch); err != nil {
		g.record(invocation, ToolGitHubCreateBranch, "denied", request, nil, err)
		return githubclient.BranchRef{}, err
	}
	response, err := g.github.CreateBranch(ctx, request)
	g.record(invocation, ToolGitHubCreateBranch, statusFor(err), request, response, err)
	return response, err
}

func (g *Gateway) CreateCommit(ctx context.Context, invocation InvocationContext, request githubclient.CreateCommitRequest) (githubclient.Commit, error) {
	if err := invocation.allows(ToolGitHubCreateCommit); err != nil {
		g.record(invocation, ToolGitHubCreateCommit, "denied", redactedCommitRequest(request), nil, err)
		return githubclient.Commit{}, err
	}
	response, err := g.github.CreateCommit(ctx, request)
	g.record(invocation, ToolGitHubCreateCommit, statusFor(err), redactedCommitRequest(request), response, err)
	return response, err
}

func (g *Gateway) CreatePullRequest(ctx context.Context, invocation InvocationContext, request githubclient.CreatePullRequestRequest) (githubclient.PullRequest, error) {
	if err := invocation.allows(ToolGitHubOpenPR); err != nil {
		g.record(invocation, ToolGitHubOpenPR, "denied", request, nil, err)
		return githubclient.PullRequest{}, err
	}
	response, err := g.github.CreatePullRequest(ctx, request)
	g.record(invocation, ToolGitHubOpenPR, statusFor(err), request, response, err)
	return response, err
}

func (g *Gateway) CommentOnIssue(ctx context.Context, invocation InvocationContext, request githubclient.CommentOnIssueRequest) (githubclient.IssueComment, error) {
	if err := invocation.allows(ToolGitHubComment); err != nil {
		g.record(invocation, ToolGitHubComment, "denied", request, nil, err)
		return githubclient.IssueComment{}, err
	}
	response, err := g.github.CommentOnIssue(ctx, request)
	g.record(invocation, ToolGitHubComment, statusFor(err), request, response, err)
	return response, err
}

func (invocation InvocationContext) allows(tool ToolName) error {
	for _, allowed := range invocation.AllowedTools {
		if allowed == tool {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrToolNotAllowed, tool)
}

func (g *Gateway) record(invocation InvocationContext, tool ToolName, status string, input any, output any, err error) {
	event := AuditEvent{
		ID:         NewAuditID(),
		WorkflowID: invocation.WorkflowID,
		TaskID:     invocation.TaskID,
		Agent:      invocation.Agent,
		Tool:       string(tool),
		Status:     status,
		Input:      input,
		Output:     output,
		OccurredAt: time.Now().UTC(),
	}
	if err != nil {
		event.Error = err.Error()
	}
	g.audit.Record(event)
}

func statusFor(err error) string {
	if err != nil {
		return "failed"
	}
	return "succeeded"
}

func redactedCommitRequest(request githubclient.CreateCommitRequest) map[string]any {
	return map[string]any{
		"repository": request.Repository,
		"branch":     request.Branch,
		"message":    request.Message,
		"file_count": len(request.Files),
	}
}
