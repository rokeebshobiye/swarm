package app

import (
	"context"
	"testing"

	"swarm/internal/platform/config"
	"swarm/packages/llm"
)

func TestBuildLLMRouterUsesProviderDefaultModel(t *testing.T) {
	router := buildLLMRouter(config.Config{LLMProvider: "fake"})

	response, err := router.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Model != "fake-coder" {
		t.Fatalf("model = %q, want fake-coder", response.Model)
	}
}

func TestBuildLLMRouterUsesConfiguredAgentModel(t *testing.T) {
	router := buildLLMRouter(config.Config{
		LLMProvider: "fake",
		LLMModel:    "shared-fallback-model",
		AgentModels: map[string]string{"nova": "nova-model"},
	})

	response, err := router.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Model != "nova-model" {
		t.Fatalf("model = %q, want nova-model", response.Model)
	}
}

func TestBuildLLMRouterUsesSharedModelWhenAgentModelIsUnset(t *testing.T) {
	router := buildLLMRouter(config.Config{
		LLMProvider: "fake",
		LLMModel:    "shared-fallback-model",
	})

	response, err := router.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityDocumentation,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Model != "shared-fallback-model" {
		t.Fatalf("model = %q, want shared-fallback-model", response.Model)
	}
}

func TestBuildLLMRouterKeepsEmbeddingDefaultWhenAgentModelIsConfigured(t *testing.T) {
	router := buildLLMRouter(config.Config{
		LLMProvider: "fake",
		LLMModel:    "shared-fallback-model",
		AgentModels: map[string]string{"nova": "nova-model"},
	})

	response, err := router.Embed(context.Background(), llm.EmbedRequest{
		Capability: llm.CapabilityEmbedding,
		Input:      []string{"hello"},
	})
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	if response.Model != "fake-embedding" {
		t.Fatalf("model = %q, want fake-embedding", response.Model)
	}
}
