package llm_test

import (
	"context"
	"testing"

	"swarm/packages/llm"
	"swarm/packages/llm/fake"
)

func TestRouterGenerateUsesConfiguredCapabilityRoute(t *testing.T) {
	router := llm.NewRouter(
		[]llm.Provider{fake.Provider{NameValue: "fake", Response: "planned"}},
		map[llm.Capability][]llm.ModelRoute{
			llm.CapabilityArchitectureReasoning: {
				{Provider: "fake", Model: "fake-planner"},
			},
		},
	)

	response, err := router.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityArchitectureReasoning,
		Messages: []llm.Message{
			{Role: "user", Content: "plan this"},
		},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Provider != "fake" {
		t.Fatalf("provider = %q, want fake", response.Provider)
	}
	if response.Model != "fake-planner" {
		t.Fatalf("model = %q, want fake-planner", response.Model)
	}
	if response.Content != "planned" {
		t.Fatalf("content = %q, want planned", response.Content)
	}
}

func TestRouterGenerateFallsBackToNextRoute(t *testing.T) {
	router := llm.NewRouter(
		[]llm.Provider{
			fake.Provider{NameValue: "primary", Fail: true},
			fake.Provider{NameValue: "fallback", Response: "fallback response"},
		},
		map[llm.Capability][]llm.ModelRoute{
			llm.CapabilityCodeGeneration: {
				{Provider: "primary", Model: "primary-coder"},
				{Provider: "fallback", Model: "fallback-coder"},
			},
		},
	)

	response, err := router.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
		Messages:   []llm.Message{{Role: "user", Content: "write code"}},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Provider != "fallback" {
		t.Fatalf("provider = %q, want fallback", response.Provider)
	}
}

func TestRouterEmbedUsesConfiguredRoute(t *testing.T) {
	router := llm.NewRouter(
		[]llm.Provider{fake.Provider{NameValue: "fake"}},
		map[llm.Capability][]llm.ModelRoute{
			llm.CapabilityEmbedding: {
				{Provider: "fake", Model: "fake-embedding"},
			},
		},
	)

	response, err := router.Embed(context.Background(), llm.EmbedRequest{
		Capability: llm.CapabilityEmbedding,
		Input:      []string{"repo summary"},
	})
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	if len(response.Vectors) != 1 {
		t.Fatalf("vector count = %d, want 1", len(response.Vectors))
	}
	if response.Model != "fake-embedding" {
		t.Fatalf("model = %q, want fake-embedding", response.Model)
	}
}
