package llm

import (
	"context"
	"errors"
	"fmt"
)

var ErrNoRoute = errors.New("no llm route configured")

type Router struct {
	providers map[string]Provider
	routes    map[Capability][]ModelRoute
}

func NewRouter(providers []Provider, routes map[Capability][]ModelRoute) *Router {
	providerMap := make(map[string]Provider, len(providers))
	for _, provider := range providers {
		providerMap[provider.Name()] = provider
	}
	return &Router{
		providers: providerMap,
		routes:    routes,
	}
}

func (r *Router) Generate(ctx context.Context, request GenerateRequest) (GenerateResponse, error) {
	routes, ok := r.routes[request.Capability]
	if !ok || len(routes) == 0 {
		return GenerateResponse{}, fmt.Errorf("%w for capability %q", ErrNoRoute, request.Capability)
	}

	var lastErr error
	for _, route := range routes {
		provider, ok := r.providers[route.Provider]
		if !ok {
			lastErr = fmt.Errorf("provider %q not registered", route.Provider)
			continue
		}

		response, err := provider.Generate(ctx, request, route)
		if err == nil {
			return response, nil
		}
		lastErr = err
	}

	return GenerateResponse{}, fmt.Errorf("all llm routes failed for capability %q: %w", request.Capability, lastErr)
}

func (r *Router) Embed(ctx context.Context, request EmbedRequest) (EmbedResponse, error) {
	routes, ok := r.routes[request.Capability]
	if !ok || len(routes) == 0 {
		return EmbedResponse{}, fmt.Errorf("%w for capability %q", ErrNoRoute, request.Capability)
	}

	var lastErr error
	for _, route := range routes {
		provider, ok := r.providers[route.Provider]
		if !ok {
			lastErr = fmt.Errorf("provider %q not registered", route.Provider)
			continue
		}

		response, err := provider.Embed(ctx, request, route)
		if err == nil {
			return response, nil
		}
		lastErr = err
	}

	return EmbedResponse{}, fmt.Errorf("all embedding routes failed for capability %q: %w", request.Capability, lastErr)
}
