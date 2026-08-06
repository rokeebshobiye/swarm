package claude

import (
	"context"
	"errors"

	"swarm/packages/llm"
)

// Provider is the Anthropic Claude adapter boundary. Real API calls will be
// implemented after the gateway contract is exercised by agents.
type Provider struct{}

func (Provider) Name() string {
	return "anthropic"
}

func (Provider) Generate(context.Context, llm.GenerateRequest, llm.ModelRoute) (llm.GenerateResponse, error) {
	return llm.GenerateResponse{}, errors.New("anthropic provider not configured")
}

func (Provider) Embed(context.Context, llm.EmbedRequest, llm.ModelRoute) (llm.EmbedResponse, error) {
	return llm.EmbedResponse{}, errors.New("anthropic provider not configured")
}
