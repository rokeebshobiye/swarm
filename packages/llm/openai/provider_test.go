package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"swarm/packages/llm"
)

func TestProviderGenerateUsesResponsesAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/responses" {
			t.Fatalf("request = %s %s, want POST /responses", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("authorization = %q", r.Header.Get("Authorization"))
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["model"] != "gpt-test" {
			t.Fatalf("model = %v, want gpt-test", body["model"])
		}
		writeJSON(t, w, map[string]any{
			"id":          "resp_1",
			"output_text": "generated text",
			"usage":       map[string]any{"input_tokens": 3, "output_tokens": 4},
		})
	}))
	defer server.Close()

	response, err := Provider{APIKey: "test-key", BaseURL: server.URL}.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
		Messages:   []llm.Message{{Role: "user", Content: "write code"}},
	}, llm.ModelRoute{Provider: "openai", Model: "gpt-test"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Content != "generated text" || response.PromptTokens != 3 || response.CompletionTokens != 4 {
		t.Fatalf("response = %+v", response)
	}
}

func TestProviderEmbedUsesEmbeddingsAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/embeddings" {
			t.Fatalf("request = %s %s, want POST /embeddings", r.Method, r.URL.Path)
		}
		writeJSON(t, w, map[string]any{
			"data": []map[string]any{{"embedding": []float32{0.1, 0.2}}},
		})
	}))
	defer server.Close()

	response, err := Provider{APIKey: "test-key", BaseURL: server.URL}.Embed(context.Background(), llm.EmbedRequest{
		Capability: llm.CapabilityEmbedding,
		Input:      []string{"repo"},
	}, llm.ModelRoute{Provider: "openai", Model: "text-embedding-test"})
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	if len(response.Vectors) != 1 || len(response.Vectors[0]) != 2 {
		t.Fatalf("vectors = %+v", response.Vectors)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode json: %v", err)
	}
}
