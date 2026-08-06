package config_test

import (
	"testing"

	"swarm/internal/platform/config"
)

func TestLoadParsesRunEmbeddedWorker(t *testing.T) {
	t.Setenv("RUN_EMBEDDED_WORKER", "false")

	cfg := config.Load()
	if cfg.RunEmbeddedWorker {
		t.Fatal("RunEmbeddedWorker = true, want false")
	}
}

func TestLoadDefaultsRunEmbeddedWorkerToTrue(t *testing.T) {
	t.Setenv("RUN_EMBEDDED_WORKER", "")

	cfg := config.Load()
	if !cfg.RunEmbeddedWorker {
		t.Fatal("RunEmbeddedWorker = false, want true")
	}
}

func TestLoadDefaultsLLMModelToEmpty(t *testing.T) {
	t.Setenv("LLM_MODEL", "")

	cfg := config.Load()
	if cfg.LLMModel != "" {
		t.Fatalf("LLMModel = %q, want empty", cfg.LLMModel)
	}
}

func TestLoadUsesConfiguredLLMModel(t *testing.T) {
	t.Setenv("LLM_MODEL", "gpt-custom")

	cfg := config.Load()
	if cfg.LLMModel != "gpt-custom" {
		t.Fatalf("LLMModel = %q, want gpt-custom", cfg.LLMModel)
	}
}

func TestLoadUsesConfiguredAgentModels(t *testing.T) {
	t.Setenv("LLM_MODEL_ATLAS", "atlas-model")
	t.Setenv("LLM_MODEL_NOVA", "nova-model")

	cfg := config.Load()
	if cfg.AgentModels["atlas"] != "atlas-model" {
		t.Fatalf("atlas model = %q, want atlas-model", cfg.AgentModels["atlas"])
	}
	if cfg.AgentModels["nova"] != "nova-model" {
		t.Fatalf("nova model = %q, want nova-model", cfg.AgentModels["nova"])
	}
}
