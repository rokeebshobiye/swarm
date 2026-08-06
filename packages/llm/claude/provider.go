package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"swarm/packages/llm"
)

const defaultBaseURL = "https://api.anthropic.com/v1"
const defaultMaxTokens = 16384

type Provider struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func (Provider) Name() string {
	return "anthropic"
}

func (p Provider) Generate(ctx context.Context, request llm.GenerateRequest, route llm.ModelRoute) (llm.GenerateResponse, error) {
	if strings.TrimSpace(p.APIKey) == "" {
		return llm.GenerateResponse{}, errors.New("anthropic api key is required")
	}
	payload := map[string]any{
		"model":      route.Model,
		"max_tokens": defaultMaxTokens,
		"messages":   anthropicMessages(request.Messages),
	}
	var response struct {
		ID         string `json:"id"`
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := p.request(ctx, http.MethodPost, "/messages", payload, &response); err != nil {
		return llm.GenerateResponse{}, err
	}
	return llm.GenerateResponse{
		Provider:         route.Provider,
		Model:            route.Model,
		Content:          anthropicText(response.Content),
		PromptTokens:     response.Usage.InputTokens,
		CompletionTokens: response.Usage.OutputTokens,
		Metadata:         map[string]any{"message_id": response.ID, "stop_reason": response.StopReason},
	}, nil
}

func (Provider) Embed(context.Context, llm.EmbedRequest, llm.ModelRoute) (llm.EmbedResponse, error) {
	return llm.EmbedResponse{}, errors.New("anthropic embeddings are not configured")
}

func (p Provider) request(ctx context.Context, method string, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(p.baseURL(), "/")+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", p.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := p.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("anthropic api returned %d: %s", resp.StatusCode, string(responseBody))
	}
	return json.Unmarshal(responseBody, out)
}

func (p Provider) baseURL() string {
	if p.BaseURL != "" {
		return p.BaseURL
	}
	return defaultBaseURL
}

func (p Provider) httpClient() *http.Client {
	if p.HTTPClient != nil {
		return p.HTTPClient
	}
	return &http.Client{Timeout: 2 * time.Minute}
}

func anthropicMessages(messages []llm.Message) []map[string]string {
	result := make([]map[string]string, 0, len(messages))
	for _, message := range messages {
		role := message.Role
		if role == "system" {
			role = "user"
		}
		result = append(result, map[string]string{"role": role, "content": message.Content})
	}
	return result
}

func anthropicText(content []struct {
	Type string `json:"type"`
	Text string `json:"text"`
}) string {
	parts := make([]string, 0, len(content))
	for _, block := range content {
		if block.Text != "" {
			parts = append(parts, block.Text)
		}
	}
	return strings.Join(parts, "\n")
}
