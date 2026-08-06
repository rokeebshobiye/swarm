package fake

import (
	"context"
	"errors"

	"swarm/packages/llm"
)

type Provider struct {
	NameValue string
	Fail      bool
	Response  string
}

func (p Provider) Name() string {
	if p.NameValue == "" {
		return "fake"
	}
	return p.NameValue
}

func (p Provider) Generate(_ context.Context, request llm.GenerateRequest, route llm.ModelRoute) (llm.GenerateResponse, error) {
	if p.Fail {
		return llm.GenerateResponse{}, errors.New("fake provider failure")
	}
	content := p.Response
	if content == "" {
		content = "fake llm response"
	}
	return llm.GenerateResponse{
		Provider:         route.Provider,
		Model:            route.Model,
		Content:          content,
		PromptTokens:     len(request.Messages),
		CompletionTokens: 1,
		CostUSD:          0,
	}, nil
}

func (p Provider) Embed(_ context.Context, request llm.EmbedRequest, route llm.ModelRoute) (llm.EmbedResponse, error) {
	if p.Fail {
		return llm.EmbedResponse{}, errors.New("fake provider failure")
	}
	vectors := make([][]float32, 0, len(request.Input))
	for range request.Input {
		vectors = append(vectors, []float32{0.1, 0.2, 0.3})
	}
	return llm.EmbedResponse{
		Provider: route.Provider,
		Model:    route.Model,
		Vectors:  vectors,
	}, nil
}
