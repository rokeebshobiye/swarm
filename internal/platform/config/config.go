package config

import "os"

type Config struct {
	Port          string
	StoreDriver   string
	QueueDriver   string
	DatabaseURL   string
	RedisURL      string
	LLMProvider   string
	WorkspaceRoot string
}

func Load() Config {
	_ = LoadDotEnv(".env")
	return Config{
		Port:          env("PORT", ":8080"),
		StoreDriver:   env("STORE_DRIVER", "memory"),
		QueueDriver:   env("QUEUE_DRIVER", "memory"),
		DatabaseURL:   env("DATABASE_URL", "postgres://agent_platform:agent_platform@localhost:5432/agent_platform?sslmode=disable"),
		RedisURL:      env("REDIS_URL", "redis://localhost:6379/0"),
		LLMProvider:   env("LLM_PROVIDER", "fake"),
		WorkspaceRoot: env("WORKSPACE_ROOT", ".workspaces"),
	}
}

func env(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
