package permissions_test

import (
	"testing"

	"swarm/internal/permissions"
	"swarm/internal/tools"
	"swarm/packages/shared"
)

func TestDefaultPolicyDoesNotAllowSentinelToOpenPRs(t *testing.T) {
	policy := permissions.DefaultPolicy()
	allowedTools, err := policy.ToolsFor(shared.AgentSentinel)
	if err != nil {
		t.Fatalf("tools for sentinel: %v", err)
	}
	for _, tool := range allowedTools {
		if tool == tools.ToolGitHubOpenPR {
			t.Fatal("sentinel must not be allowed to open PRs")
		}
	}
}

func TestDefaultPolicyAllowsNovaToOpenPRs(t *testing.T) {
	policy := permissions.DefaultPolicy()
	allowedTools, err := policy.ToolsFor(shared.AgentNova)
	if err != nil {
		t.Fatalf("tools for nova: %v", err)
	}
	for _, tool := range allowedTools {
		if tool == tools.ToolGitHubOpenPR {
			return
		}
	}
	t.Fatal("nova should be allowed to open PRs")
}
