package permissions

import (
	"fmt"

	"swarm/internal/tools"
	"swarm/packages/shared"
)

type Permission string

const (
	PermissionRepositoryRead         Permission = "repository.read"
	PermissionRepositoryWrite        Permission = "repository.write"
	PermissionRepositoryCreateBranch Permission = "repository.create_branch"
	PermissionRepositoryOpenPR       Permission = "repository.open_pr"
	PermissionRepositoryComment      Permission = "repository.comment"
	PermissionMemoryRead             Permission = "memory.read"
	PermissionMemoryWrite            Permission = "memory.write"
	PermissionLLMInvoke              Permission = "llm.invoke"
	PermissionDeploymentPlan         Permission = "deployment.plan"
)

type Profile struct {
	Agent       shared.AgentID   `json:"agent"`
	Permissions []Permission     `json:"permissions"`
	Tools       []tools.ToolName `json:"tools"`
}

type Policy struct {
	profiles map[shared.AgentID]Profile
}

func DefaultPolicy() Policy {
	profiles := []Profile{
		{
			Agent: shared.AgentAtlas,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionMemoryRead,
				PermissionMemoryWrite,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{tools.ToolGitHubRead},
		},
		{
			Agent: shared.AgentNova,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionRepositoryWrite,
				PermissionRepositoryCreateBranch,
				PermissionRepositoryOpenPR,
				PermissionMemoryRead,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{
				tools.ToolGitHubRead,
				tools.ToolGitHubCreateBranch,
				tools.ToolGitHubCreateCommit,
				tools.ToolGitHubOpenPR,
			},
		},
		{
			Agent: shared.AgentLuna,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionRepositoryWrite,
				PermissionRepositoryCreateBranch,
				PermissionMemoryRead,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{
				tools.ToolGitHubRead,
				tools.ToolGitHubCreateBranch,
				tools.ToolGitHubCreateCommit,
			},
		},
		{
			Agent: shared.AgentSentinel,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionRepositoryComment,
				PermissionMemoryRead,
				PermissionMemoryWrite,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{
				tools.ToolGitHubRead,
				tools.ToolGitHubComment,
			},
		},
		{
			Agent: shared.AgentForge,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionDeploymentPlan,
				PermissionMemoryRead,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{tools.ToolGitHubRead},
		},
		{
			Agent: shared.AgentHermes,
			Permissions: []Permission{
				PermissionRepositoryRead,
				PermissionRepositoryWrite,
				PermissionRepositoryCreateBranch,
				PermissionMemoryRead,
				PermissionMemoryWrite,
				PermissionLLMInvoke,
			},
			Tools: []tools.ToolName{
				tools.ToolGitHubRead,
				tools.ToolGitHubCreateBranch,
				tools.ToolGitHubCreateCommit,
			},
		},
	}

	byAgent := make(map[shared.AgentID]Profile, len(profiles))
	for _, profile := range profiles {
		byAgent[profile.Agent] = profile
	}
	return Policy{profiles: byAgent}
}

func (p Policy) ProfileFor(agent shared.AgentID) (Profile, error) {
	profile, ok := p.profiles[agent]
	if !ok {
		return Profile{}, fmt.Errorf("permission profile not found for agent %q", agent)
	}
	return profile, nil
}

func (p Policy) ToolsFor(agent shared.AgentID) ([]tools.ToolName, error) {
	profile, err := p.ProfileFor(agent)
	if err != nil {
		return nil, err
	}
	return append([]tools.ToolName(nil), profile.Tools...), nil
}

func (p Policy) PermissionsFor(agent shared.AgentID) ([]Permission, error) {
	profile, err := p.ProfileFor(agent)
	if err != nil {
		return nil, err
	}
	return append([]Permission(nil), profile.Permissions...), nil
}
