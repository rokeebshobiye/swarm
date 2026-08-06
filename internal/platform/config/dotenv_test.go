package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"swarm/internal/platform/config"
)

func TestLoadDotEnvDoesNotOverrideExistingEnvironment(t *testing.T) {
	t.Setenv("AGENT_PLATFORM_TEST_VALUE", "from-env")

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	if err := os.WriteFile(path, []byte("AGENT_PLATFORM_TEST_VALUE=from-file\nAGENT_PLATFORM_FILE_ONLY=loaded\n"), 0o600); err != nil {
		t.Fatalf("write dotenv: %v", err)
	}

	if err := config.LoadDotEnv(path); err != nil {
		t.Fatalf("load dotenv: %v", err)
	}

	if got := os.Getenv("AGENT_PLATFORM_TEST_VALUE"); got != "from-env" {
		t.Fatalf("existing env = %q, want from-env", got)
	}
	if got := os.Getenv("AGENT_PLATFORM_FILE_ONLY"); got != "loaded" {
		t.Fatalf("file env = %q, want loaded", got)
	}
}
