package llm

import "context"

type Capability string

const (
	CapabilityArchitectureReasoning Capability = "architecture_reasoning"
	CapabilityCodeGeneration        Capability = "code_generation"
	CapabilityCodeReview            Capability = "code_review"
	CapabilityDocumentation         Capability = "documentation"
	CapabilityEmbedding             Capability = "embedding"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GenerateRequest struct {
	Capability Capability     `json:"capability"`
	Messages   []Message      `json:"messages"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type GenerateResponse struct {
	Provider         string         `json:"provider"`
	Model            string         `json:"model"`
	Content          string         `json:"content"`
	PromptTokens     int            `json:"prompt_tokens"`
	CompletionTokens int            `json:"completion_tokens"`
	CostUSD          float64        `json:"cost_usd"`
	Metadata         map[string]any `json:"metadata,omitempty"`
}

type EmbedRequest struct {
	Capability Capability     `json:"capability"`
	Input      []string       `json:"input"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type EmbedResponse struct {
	Provider string      `json:"provider"`
	Model    string      `json:"model"`
	Vectors  [][]float32 `json:"vectors"`
}

type Provider interface {
	Name() string
	Generate(context.Context, GenerateRequest, ModelRoute) (GenerateResponse, error)
	Embed(context.Context, EmbedRequest, ModelRoute) (EmbedResponse, error)
}

type ModelRoute struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}
