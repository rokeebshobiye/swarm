package agents

import (
	"fmt"

	agentsdk "swarm/packages/agent-sdk"
)

type Registry struct {
	agents map[string]agentsdk.Agent
}

func NewRegistry(agentList ...agentsdk.Agent) *Registry {
	registry := &Registry{agents: map[string]agentsdk.Agent{}}
	for _, agent := range agentList {
		registry.agents[agent.Name()] = agent
	}
	return registry
}

func (r *Registry) Get(name string) (agentsdk.Agent, error) {
	agent, ok := r.agents[name]
	if !ok {
		return nil, fmt.Errorf("agent %q not registered", name)
	}
	return agent, nil
}
