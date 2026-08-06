package claude

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"swarm/packages/llm"
)

func TestProviderGenerateUsesMessagesAPI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/messages" {
			t.Fatalf("request = %s %s, want POST /messages", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "test-key" {
			t.Fatalf("x-api-key = %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Fatal("anthropic-version header is empty")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body["model"] != "claude-test" {
			t.Fatalf("model = %v, want claude-test", body["model"])
		}
		writeJSON(t, w, map[string]any{
			"id":      "msg_1",
			"content": []map[string]string{{"type": "text", "text": "reviewed"}},
			"usage":   map[string]any{"input_tokens": 5, "output_tokens": 6},
		})
	}))
	defer server.Close()

	response, err := Provider{APIKey: "test-key", BaseURL: server.URL}.Generate(context.Background(), llm.GenerateRequest{
		Capability: llm.CapabilityCodeReview,
		Messages:   []llm.Message{{Role: "user", Content: "review code"}},
	}, llm.ModelRoute{Provider: "anthropic", Model: "claude-test"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if response.Content != "reviewed" || response.PromptTokens != 5 || response.CompletionTokens != 6 {
		t.Fatalf("response = %+v", response)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode json: %v", err)
	}
}
