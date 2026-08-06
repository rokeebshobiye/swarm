package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"swarm/packages/llm"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com/v1beta"

type Provider struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func (Provider) Name() string {
	return "google"
}

func (p Provider) Generate(ctx context.Context, request llm.GenerateRequest, route llm.ModelRoute) (llm.GenerateResponse, error) {
	if strings.TrimSpace(p.APIKey) == "" {
		return llm.GenerateResponse{}, errors.New("gemini api key is required")
	}
	payload := map[string]any{
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]string{{"text": messagesText(request.Messages)}},
			},
		},
	}
	var response struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount     int `json:"promptTokenCount"`
			CandidatesTokenCount int `json:"candidatesTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := p.request(ctx, http.MethodPost, fmt.Sprintf("/models/%s:generateContent", url.PathEscape(route.Model)), payload, &response); err != nil {
		return llm.GenerateResponse{}, err
	}
	return llm.GenerateResponse{
		Provider:         route.Provider,
		Model:            route.Model,
		Content:          candidateText(response.Candidates),
		PromptTokens:     response.UsageMetadata.PromptTokenCount,
		CompletionTokens: response.UsageMetadata.CandidatesTokenCount,
	}, nil
}

func (p Provider) Embed(ctx context.Context, request llm.EmbedRequest, route llm.ModelRoute) (llm.EmbedResponse, error) {
	if strings.TrimSpace(p.APIKey) == "" {
		return llm.EmbedResponse{}, errors.New("gemini api key is required")
	}
	vectors := make([][]float32, 0, len(request.Input))
	for _, input := range request.Input {
		payload := map[string]any{
			"model": "models/" + route.Model,
			"content": map[string]any{
				"parts": []map[string]string{{"text": input}},
			},
		}
		var response struct {
			Embedding struct {
				Values []float32 `json:"values"`
			} `json:"embedding"`
		}
		if err := p.request(ctx, http.MethodPost, fmt.Sprintf("/models/%s:embedContent", url.PathEscape(route.Model)), payload, &response); err != nil {
			return llm.EmbedResponse{}, err
		}
		vectors = append(vectors, response.Embedding.Values)
	}
	return llm.EmbedResponse{Provider: route.Provider, Model: route.Model, Vectors: vectors}, nil
}

func (p Provider) request(ctx context.Context, method string, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(p.baseURL(), "/") + path
	separator := "?"
	if strings.Contains(endpoint, "?") {
		separator = "&"
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint+separator+"key="+url.QueryEscape(p.APIKey), bytes.NewReader(payload))
	if err != nil {
		return err
	}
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
		return fmt.Errorf("gemini api returned %d: %s", resp.StatusCode, string(responseBody))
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

func candidateText(candidates []struct {
	Content struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"content"`
}) string {
	var parts []string
	for _, candidate := range candidates {
		for _, part := range candidate.Content.Parts {
			if part.Text != "" {
				parts = append(parts, part.Text)
			}
		}
	}
	return strings.Join(parts, "\n")
}
