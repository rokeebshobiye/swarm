package openai

import (
	"context"
	"errors"

	"swarm/packages/llm"
)

// Provider is the OpenAI adapter boundary. Real API calls will be implemented
// after agent prompts and structured output contracts are stable.
type Provider struct{}

func (Provider) Name() string {
	return "openai"
}

func (Provider) Generate(context.Context, llm.GenerateRequest, llm.ModelRoute) (llm.GenerateResponse, error) {
	return llm.GenerateResponse{}, errors.New("openai provider not configured")
}

func (Provider) Embed(context.Context, llm.EmbedRequest, llm.ModelRoute) (llm.EmbedResponse, error) {
	return llm.EmbedResponse{}, errors.New("openai provider not configured")
}
