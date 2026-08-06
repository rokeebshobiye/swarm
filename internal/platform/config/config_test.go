package config_test

import (
	"testing"

	"swarm/internal/platform/config"
)

func TestLoadParsesRunEmbeddedWorker(t *testing.T) {
	t.Setenv("RUN_EMBEDDED_WORKER", "false")

	cfg := config.Load()
	if cfg.RunEmbeddedWorker {
		t.Fatal("RunEmbeddedWorker = true, want false")
	}
}

func TestLoadDefaultsRunEmbeddedWorkerToTrue(t *testing.T) {
	t.Setenv("RUN_EMBEDDED_WORKER", "")

	cfg := config.Load()
	if !cfg.RunEmbeddedWorker {
		t.Fatal("RunEmbeddedWorker = false, want true")
	}
}
