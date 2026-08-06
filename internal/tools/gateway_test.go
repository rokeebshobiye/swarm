package tools_test

import (
	"context"
	"errors"
	"testing"

	"swarm/internal/tools"
	githubclient "swarm/packages/github-client"
	githubfake "swarm/packages/github-client/fake"
)

func TestGatewayAllowsAndAuditsPermittedGitHubOperation(t *testing.T) {
	gateway := tools.NewGateway(githubfake.NewClient(), tools.NewAuditLog())
	invocation := tools.InvocationContext{
		WorkflowID:   "wf_test",
		TaskID:       "task_test",
		Agent:        "nova",
		AllowedTools: []tools.ToolName{tools.ToolGitHubCreateBranch},
	}

	branch, err := gateway.CreateBranch(context.Background(), invocation, githubclient.CreateBranchRequest{
		Repository: githubclient.RepositoryRef{Owner: "org", Name: "repo"},
		BaseBranch: "main",
		NewBranch:  "agent/wf_test/change",
	})
	if err != nil {
		t.Fatalf("create branch: %v", err)
	}
	if branch.Name != "agent/wf_test/change" {
		t.Fatalf("branch = %q, want agent/wf_test/change", branch.Name)
	}

	events := gateway.AuditEvents()
	if len(events) != 1 {
		t.Fatalf("audit event count = %d, want 1", len(events))
	}
	if events[0].Status != "succeeded" {
		t.Fatalf("audit status = %q, want succeeded", events[0].Status)
	}
}

func TestGatewayDeniesAndAuditsUnpermittedGitHubOperation(t *testing.T) {
	gateway := tools.NewGateway(githubfake.NewClient(), tools.NewAuditLog())
	invocation := tools.InvocationContext{
		WorkflowID:   "wf_test",
		TaskID:       "task_test",
		Agent:        "sentinel",
		AllowedTools: []tools.ToolName{tools.ToolGitHubRead},
	}

	_, err := gateway.CreatePullRequest(context.Background(), invocation, githubclient.CreatePullRequestRequest{
		Repository: githubclient.RepositoryRef{Owner: "org", Name: "repo"},
		Title:      "Change",
		Head:       "agent/change",
		Base:       "main",
	})
	if !errors.Is(err, tools.ErrToolNotAllowed) {
		t.Fatalf("error = %v, want ErrToolNotAllowed", err)
	}

	events := gateway.AuditEvents()
	if len(events) != 1 {
		t.Fatalf("audit event count = %d, want 1", len(events))
	}
	if events[0].Status != "denied" {
		t.Fatalf("audit status = %q, want denied", events[0].Status)
	}
}
