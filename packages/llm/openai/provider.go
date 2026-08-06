package openai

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

const defaultBaseURL = "https://api.openai.com/v1"

type Provider struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func (Provider) Name() string {
	return "openai"
}

func (p Provider) Generate(ctx context.Context, request llm.GenerateRequest, route llm.ModelRoute) (llm.GenerateResponse, error) {
	if strings.TrimSpace(p.APIKey) == "" {
		return llm.GenerateResponse{}, errors.New("openai api key is required")
	}
	payload := map[string]any{
		"model": route.Model,
		"input": messagesText(request.Messages),
	}
	var response struct {
		ID         string `json:"id"`
		OutputText string `json:"output_text"`
		Output     []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := p.request(ctx, http.MethodPost, "/responses", payload, &response); err != nil {
		return llm.GenerateResponse{}, err
	}
	content := response.OutputText
	if content == "" {
		content = outputContent(response.Output)
	}
	return llm.GenerateResponse{
		Provider:         route.Provider,
		Model:            route.Model,
		Content:          content,
		PromptTokens:     response.Usage.InputTokens,
		CompletionTokens: response.Usage.OutputTokens,
		Metadata:         map[string]any{"response_id": response.ID},
	}, nil
}

func (p Provider) Embed(ctx context.Context, request llm.EmbedRequest, route llm.ModelRoute) (llm.EmbedResponse, error) {
	if strings.TrimSpace(p.APIKey) == "" {
		return llm.EmbedResponse{}, errors.New("openai api key is required")
	}
	payload := map[string]any{
		"model": route.Model,
		"input": request.Input,
	}
	var response struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := p.request(ctx, http.MethodPost, "/embeddings", payload, &response); err != nil {
		return llm.EmbedResponse{}, err
	}
	vectors := make([][]float32, 0, len(response.Data))
	for _, item := range response.Data {
		vectors = append(vectors, item.Embedding)
	}
	return llm.EmbedResponse{Provider: route.Provider, Model: route.Model, Vectors: vectors}, nil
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
	req.Header.Set("Authorization", "Bearer "+p.APIKey)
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
		return fmt.Errorf("openai api returned %d: %s", resp.StatusCode, string(responseBody))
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

func messagesText(messages []llm.Message) string {
	lines := make([]string, 0, len(messages))
	for _, message := range messages {
		lines = append(lines, message.Role+": "+message.Content)
	}
	return strings.Join(lines, "\n")
}

func outputContent(output []struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}) string {
	var parts []string
	for _, item := range output {
		for _, content := range item.Content {
			if content.Text != "" {
				parts = append(parts, content.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}
