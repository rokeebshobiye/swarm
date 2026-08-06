package config

import (
	"os"
	"strings"
)

type Config struct {
	Port                    string
	StoreDriver             string
	QueueDriver             string
	MemoryDriver            string
	DatabaseURL             string
	RedisURL                string
	LLMProvider             string
	LLMModel                string
	AgentModels             map[string]string
	RunEmbeddedWorker       bool
	APIAdminTokens          []string
	APIOperatorTokens       []string
	APIViewerTokens         []string
	OpenAIAPIKey            string
	OpenAIBaseURL           string
	AnthropicAPIKey         string
	AnthropicBaseURL        string
	GeminiAPIKey            string
	GeminiBaseURL           string
	WorkspaceRoot           string
	GitHubClient            string
	GitHubToken             string
	GitHubAppID             string
	GitHubAppInstallationID string
	GitHubAppPrivateKey     string
	GitHubAppPrivateKeyFile string
	GitHubAPIBaseURL        string
	GitHubWebhookSecret     string
}

func Load() Config {
	_ = LoadDotEnv(".env")
	return Config{
		Port:                    env("PORT", ":8080"),
		StoreDriver:             env("STORE_DRIVER", "memory"),
		QueueDriver:             env("QUEUE_DRIVER", "memory"),
		MemoryDriver:            env("MEMORY_DRIVER", "memory"),
		DatabaseURL:             env("DATABASE_URL", "postgres://agent_platform:agent_platform@localhost:5432/agent_platform?sslmode=disable"),
		RedisURL:                env("REDIS_URL", "redis://localhost:6379/0"),
		LLMProvider:             env("LLM_PROVIDER", "fake"),
		LLMModel:                env("LLM_MODEL", ""),
		AgentModels:             loadAgentModels(),
		RunEmbeddedWorker:       envBool("RUN_EMBEDDED_WORKER", true),
		APIAdminTokens:          envList("API_ADMIN_TOKENS"),
		APIOperatorTokens:       envList("API_OPERATOR_TOKENS"),
		APIViewerTokens:         envList("API_VIEWER_TOKENS"),
		OpenAIAPIKey:            env("OPENAI_API_KEY", ""),
		OpenAIBaseURL:           env("OPENAI_BASE_URL", ""),
		AnthropicAPIKey:         env("ANTHROPIC_API_KEY", ""),
		AnthropicBaseURL:        env("ANTHROPIC_BASE_URL", ""),
		GeminiAPIKey:            env("GEMINI_API_KEY", ""),
		GeminiBaseURL:           env("GEMINI_BASE_URL", ""),
		WorkspaceRoot:           env("WORKSPACE_ROOT", ".workspaces"),
		GitHubClient:            env("GITHUB_CLIENT", "fake"),
		GitHubToken:             env("GITHUB_TOKEN", ""),
		GitHubAppID:             env("GITHUB_APP_ID", ""),
		GitHubAppInstallationID: env("GITHUB_APP_INSTALLATION_ID", ""),
		GitHubAppPrivateKey:     normalizePrivateKey(env("GITHUB_APP_PRIVATE_KEY", "")),
		GitHubAppPrivateKeyFile: env("GITHUB_APP_PRIVATE_KEY_FILE", ""),
		GitHubAPIBaseURL:        env("GITHUB_API_BASE_URL", ""),
		GitHubWebhookSecret:     env("GITHUB_WEBHOOK_SECRET", ""),
	}
}

func loadAgentModels() map[string]string {
	models := make(map[string]string)
	for _, agent := range []string{"atlas", "nova", "sentinel", "hermes", "luna", "forge", "orion"} {
		key := "LLM_MODEL_" + strings.ToUpper(agent)
		if model := strings.TrimSpace(os.Getenv(key)); model != "" {
			models[agent] = model
		}
	}
	return models
}

func normalizePrivateKey(value string) string {
	return strings.ReplaceAll(value, `\n`, "\n")
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "":
		return fallback
	case "1", "true", "yes", "y", "on":
		return true
	case "0", "false", "no", "n", "off":
		return false
	default:
		return fallback
	}
}

func envList(key string) []string {
	raw := os.Getenv(key)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}
