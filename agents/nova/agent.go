package nova

import (
	"context"

	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Nova backend engineering agent.
type Agent struct{}

func (Agent) Name() string {
	return "nova"
}

func (Agent) Capabilities() []string {
	return []string{"backend.implementation"}
}

func (Agent) Execute(_ context.Context, task agentsdk.Task) (agentsdk.Result, error) {
	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "nova",
		Status:  "succeeded",
		Summary: "Nova placeholder completed. Real repository editing will be added after the orchestration spine is stable.",
	}, nil
}
