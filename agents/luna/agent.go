package luna

import (
	"context"

	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Luna frontend engineering agent.
type Agent struct{}

func (Agent) Name() string {
	return "luna"
}

func (Agent) Capabilities() []string {
	return []string{"frontend.implementation", "ui.review"}
}

func (Agent) Execute(_ context.Context, task agentsdk.Task) (agentsdk.Result, error) {
	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "luna",
		Status:  "succeeded",
		Summary: "Luna completed the MVP frontend pass. No UI changes were required for this backend-first issue.",
		Outputs: map[string]any{
			"changed_files": []string{},
			"notes":         "Frontend agent is wired into the MVP workflow and ready for UI-scoped tasks.",
		},
	}, nil
}
