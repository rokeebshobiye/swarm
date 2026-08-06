package gemini

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"swarm/packages/llm"
)

func TestProviderGenerateUsesGenerateContentAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/models/gemini-test:generateContent" {
			t.Fatalf("request = %s %s, want POST /models/gemini-test:generateContent", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("key = %q", r.URL.Query().Get("key"))
		}
		writeJSON(t, w, map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]string{{"text": "documented"}}}},
			},
			"usageMetadata": map[string]any{"promptTokenCount": 7, "candidatesTokenCount": 8},
		})
	}))
	defer server.Close()

	response, err := Provider{APIKey: "test-key", BaseURL: server.URL}.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityDocumentation,
		Messages:   []llm.Message{{Role: "user", Content: "write docs"}},
	}, llm.ModelRoute{Provider: "google", Model: "gemini-test"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Content != "documented" || response.PromptTokens != 7 || response.CompletionTokens != 8 {
		t.Fatalf("response = %+v", response)
	}
}

func TestProviderEmbedUsesEmbedContentAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/models/gemini-embedding-test:embedContent" {
			t.Fatalf("request = %s %s, want POST /models/gemini-embedding-test:embedContent", r.Method, r.URL.Path)
		}
		writeJSON(t, w, map[string]any{
			"embedding": map[string]any{"values": []float32{0.3, 0.4}},
		})
	}))
	defer server.Close()

	response, err := Provider{APIKey: "test-key", BaseURL: server.URL}.Embed(context.Background(), llm.EmbedRequest{
		Capability: llm.CapabilityEmbedding,
		Input:      []string{"repo"},
	}, llm.ModelRoute{Provider: "google", Model: "gemini-embedding-test"})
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
