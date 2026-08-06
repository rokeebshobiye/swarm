package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	atlasagent "swarm/agents/atlas"
	forgeagent "swarm/agents/forge"
	hermesagent "swarm/agents/hermes"
	lunaagent "swarm/agents/luna"
	novaagent "swarm/agents/nova"
	sentinelagent "swarm/agents/sentinel"
	"swarm/internal/agents"
	"swarm/internal/coding"
	"swarm/internal/domain"
	"swarm/internal/orion"
	"swarm/internal/platform/config"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
	"swarm/internal/tools"
	"swarm/internal/workspace"
	agentbundle "swarm/packages/agent-sdk/bundle"
	githubclient "swarm/packages/github-client"
	"swarm/packages/github-client/githubapp"
	"swarm/packages/llm"
	"swarm/packages/llm/claude"
	"swarm/packages/llm/fake"
	"swarm/packages/llm/gemini"
	"swarm/packages/llm/openai"
	"swarm/packages/memory"
	"swarm/packages/memory/deterministic"
	"swarm/packages/memory/memorystore"
	memorypostgres "swarm/packages/memory/postgresstore"
)

type App struct {
	Store     domain.Store
	Queue     domain.Queue
	Orion     *orion.Service
	Worker    *runtime.Worker
	Scheduler *runtime.Scheduler
	LLM       *llm.Router
	Tools     *tools.Gateway
	Memory    *memory.Service
	Bundles   *agentbundle.Catalog
	Workspace *workspace.Manager
	Config    config.Config
	Logger    *slog.Logger
	closers   []io.Closer
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	githubClient, err := buildGitHubClient(cfg)
	if err != nil {
		return nil, err
	}
	return newWithGitHubClient(ctx, cfg, githubClient)
}

// NewWithGitHubClient builds an application with an injected client. It is
// intended for deterministic tests; production startup always uses GitHub App.
func NewWithGitHubClient(ctx context.Context, cfg config.Config, githubClient githubclient.Client) (*App, error) {
	return newWithGitHubClient(ctx, cfg, githubClient)
}

func newWithGitHubClient(ctx context.Context, cfg config.Config, githubClient githubclient.Client) (*App, error) {
	if githubClient == nil {
		return nil, errors.New("github client is required")
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	store, storeCloser, err := buildStore(ctx, cfg)
	if err != nil {
		return nil, err
	}
	queue, queueCloser, err := buildQueue(ctx, cfg)
	if err != nil {
		if storeCloser != nil {
			_ = storeCloser.Close()
		}
		return nil, err
	}
	bundleCatalog, err := agents.NewBundleCatalog()
	if err != nil {
		for _, closer := range compactClosers(storeCloser, queueCloser) {
			_ = closer.Close()
		}
		return nil, fmt.Errorf("load agent bundles: %w", err)
	}

	llmRouter := buildLLMRouter(cfg)
	toolGateway := tools.NewGateway(githubClient, tools.NewAuditLog())
	memoryStore, memoryCloser, err := buildMemoryStore(ctx, cfg)
	if err != nil {
		for _, closer := range compactClosers(storeCloser, queueCloser) {
			_ = closer.Close()
		}
		return nil, err
	}
	memoryService := memory.NewService(memoryStore, deterministic.Embedder{})
	workspaceManager, err := workspace.NewManager(cfg.WorkspaceRoot)
	if err != nil {
		for _, closer := range compactClosers(storeCloser, queueCloser, memoryCloser) {
			_ = closer.Close()
		}
		return nil, err
	}
	if tokenProvider, ok := githubClient.(interface {
		AccessToken(context.Context) (string, error)
	}); ok {
		workspaceManager.SetGitTokenProvider(tokenProvider.AccessToken)
	}
	registry := agents.NewRegistry(
		atlasagent.Agent{WorkspaceManager: workspaceManager, Analyzer: workspace.NewAnalyzer()},
		novaagent.Agent{WorkspaceManager: workspaceManager, ToolGateway: toolGateway, Coder: coding.New(llmRouter, bundleCatalog)},
		lunaagent.Agent{WorkspaceManager: workspaceManager, Coder: coding.New(llmRouter, bundleCatalog)},
		sentinelagent.Agent{WorkspaceManager: workspaceManager},
		forgeagent.Agent{WorkspaceManager: workspaceManager, Analyzer: workspace.NewAnalyzer()},
		hermesagent.Agent{WorkspaceManager: workspaceManager},
	)

	return &App{
		Store:     store,
		Queue:     queue,
		Orion:     orion.NewService(store, queue),
		Worker:    runtime.NewWorker(store, queue, registry, logger, "worker-local"),
		Scheduler: runtime.NewScheduler(store, queue, logger, 5*time.Second),
		LLM:       llmRouter,
		Tools:     toolGateway,
		Memory:    memoryService,
		Bundles:   bundleCatalog,
		Workspace: workspaceManager,
		Config:    cfg,
		Logger:    logger,
		closers:   compactClosers(storeCloser, queueCloser, memoryCloser),
	}, nil
}

func buildGitHubClient(cfg config.Config) (githubclient.Client, error) {
	if cfg.GitHubAppPrivateKeyFile == "" {
		return nil, errors.New("GITHUB_APP_PRIVATE_KEY_FILE is required")
	}
	privateKey, err := os.ReadFile(cfg.GitHubAppPrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("read GITHUB_APP_PRIVATE_KEY_FILE: %w", err)
	}
	return githubapp.New(githubapp.Config{
		AppID:          cfg.GitHubAppID,
		InstallationID: cfg.GitHubAppInstallationID,
		PrivateKeyPEM:  string(privateKey),
		BaseURL:        cfg.GitHubAPIBaseURL,
	})
}

func buildMemoryStore(ctx context.Context, cfg config.Config) (memory.Store, io.Closer, error) {
	switch cfg.MemoryDriver {
	case "memory":
		return memorystore.New(), nil, nil
	case "postgres":
		store, err := memorypostgres.New(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, nil, err
		}
		return store, store, nil
	default:
		return nil, nil, fmt.Errorf("unsupported MEMORY_DRIVER %q", cfg.MemoryDriver)
	}
}

func (a *App) Close() error {
	var closeErr error
	for _, closer := range a.closers {
		if err := closer.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
}

func buildStore(ctx context.Context, cfg config.Config) (domain.Store, io.Closer, error) {
	switch cfg.StoreDriver {
	case "memory":
		return memstore.NewMemoryStore(), nil, nil
	case "postgres":
		store, err := memstore.NewPostgresStore(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, nil, err
		}
		return store, storeCloser{store}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported STORE_DRIVER %q", cfg.StoreDriver)
	}
}

func buildQueue(ctx context.Context, cfg config.Config) (domain.Queue, io.Closer, error) {
	switch cfg.QueueDriver {
	case "memory":
		return memqueue.NewMemoryQueue(100), nil, nil
	case "redis":
		queue, err := memqueue.NewRedisQueue(ctx, cfg.RedisURL)
		if err != nil {
			return nil, nil, err
		}
		return queue, queue, nil
	default:
		return nil, nil, fmt.Errorf("unsupported QUEUE_DRIVER %q", cfg.QueueDriver)
	}
}

func buildLLMRouter(cfg config.Config) *llm.Router {
	defaultProvider := cfg.LLMProvider
	if defaultProvider == "" {
		defaultProvider = "fake"
	}

	return llm.NewRouter(
		[]llm.Provider{
			fake.Provider{NameValue: "fake"},
			openai.Provider{APIKey: cfg.OpenAIAPIKey, BaseURL: cfg.OpenAIBaseURL},
			claude.Provider{APIKey: cfg.AnthropicAPIKey, BaseURL: cfg.AnthropicBaseURL},
			gemini.Provider{APIKey: cfg.GeminiAPIKey, BaseURL: cfg.GeminiBaseURL},
		},
		map[llm.Capability][]llm.ModelRoute{
			llm.CapabilityArchitectureReasoning: {
				{Provider: defaultProvider, Model: modelFor(defaultProvider, "planner", configuredAgentModel(cfg, "atlas"))},
				{Provider: "fake", Model: "fake-planner"},
			},
			llm.CapabilityCodeGeneration: {
				{Provider: defaultProvider, Model: modelFor(defaultProvider, "coder", configuredAgentModel(cfg, "nova"))},
				{Provider: "fake", Model: "fake-coder"},
			},
			llm.CapabilityCodeReview: {
				{Provider: defaultProvider, Model: modelFor(defaultProvider, "reviewer", configuredAgentModel(cfg, "sentinel"))},
				{Provider: "fake", Model: "fake-reviewer"},
			},
			llm.CapabilityDocumentation: {
				{Provider: defaultProvider, Model: modelFor(defaultProvider, "documenter", configuredAgentModel(cfg, "hermes"))},
				{Provider: "fake", Model: "fake-documenter"},
			},
			llm.CapabilityEmbedding: {
				{Provider: defaultProvider, Model: modelFor(defaultProvider, "embedding", cfg.LLMModel)},
				{Provider: "fake", Model: "fake-embedding"},
			},
		},
	)
}

func configuredAgentModel(cfg config.Config, agent string) string {
	if model := strings.TrimSpace(cfg.AgentModels[agent]); model != "" {
		return model
	}
	return cfg.LLMModel
}

func modelFor(provider string, capability string, override string) string {
	if capability != "embedding" {
		if override = strings.TrimSpace(override); override != "" {
			return override
		}
	}

	switch provider {
	case "openai":
		if capability == "embedding" {
			return "text-embedding-3-small"
		}
		return "gpt-5"
	case "anthropic":
		return "claude-sonnet-5"
	case "google":
		return "gemini-pro"
	default:
		return "fake-" + capability
	}
}

func compactClosers(closers ...io.Closer) []io.Closer {
	compacted := make([]io.Closer, 0, len(closers))
	for _, closer := range closers {
		if closer != nil {
			compacted = append(compacted, closer)
		}
	}
	return compacted
}

type storeCloser struct {
	store *memstore.PostgresStore
}

func (c storeCloser) Close() error {
	c.store.Close()
	return nil
}
