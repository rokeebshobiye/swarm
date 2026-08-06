package atlas

import (
	"context"
	"fmt"

	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Atlas architecture and planning agent.
type Agent struct{}

func (Agent) Name() string {
	return "atlas"
}

func (Agent) Capabilities() []string {
	return []string{"architecture.analysis", "implementation.planning"}
}

func (Agent) Execute(_ context.Context, task agentsdk.Task) (agentsdk.Result, error) {
	requirement, _ := task.Input["requirement"].(string)
	if requirement == "" {
		requirement = "No requirement text provided."
	}

	summary := fmt.Sprintf("Atlas analysed the requirement and produced an MVP implementation plan: %q", requirement)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "atlas",
		Status:  "succeeded",
		Summary: summary,
		Outputs: map[string]any{
			"affected_modules": []string{"workflow-engine", "task-service", "agent-runtime"},
			"recommended_tasks": []map[string]any{
				{
					"agent":     "nova",
					"task_type": "backend.implementation",
					"title":     "Implement the backend changes described by the architecture plan",
				},
				{
					"agent":     "sentinel",
					"task_type": "code.review",
					"title":     "Review implementation against architecture plan",
				},
			},
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "architecture_plan",
				Name: "atlas-plan.md",
				URI:  "memory://atlas-plan/" + task.ID,
				Data: map[string]any{
					"plan": "Create a narrow vertical slice first, then add provider-backed LLM, GitHub writes, durable storage, and deployment automation.",
				},
			},
		},
	}, nil
}
