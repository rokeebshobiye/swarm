package agents

import (
	"testing"

	"swarm/packages/agent-sdk/bundle"
)

func TestNewBundleCatalogLoadsAllAgents(t *testing.T) {
	catalog, err := NewBundleCatalog()
	if err != nil {
		t.Fatalf("NewBundleCatalog() error = %v", err)
	}
	for _, name := range []string{"orion", "atlas", "nova", "luna", "sentinel", "forge", "hermes"} {
		agent, ok := catalog.Agents[name]
		if !ok {
			t.Fatalf("agent %q is not registered", name)
		}
		if agent.Manifest.Name != name || agent.System == "" || len(agent.Skills) == 0 {
			t.Fatalf("agent %q bundle is incomplete", name)
		}
	}
}

func TestBundleCatalogSelectsTaskSkill(t *testing.T) {
	catalog, err := NewBundleCatalog()
	if err != nil {
		t.Fatalf("NewBundleCatalog() error = %v", err)
	}
	prompt, err := catalog.Compose(bundle.ComposeRequest{
		Agent:    "nova",
		TaskType: "backend.implementation",
	})
	if err != nil {
		t.Fatalf("Compose() error = %v", err)
	}
	if len(prompt.Skills) != 1 || prompt.Skills[0] != "backend-implementation" {
		t.Fatalf("selected skills = %#v", prompt.Skills)
	}
}
