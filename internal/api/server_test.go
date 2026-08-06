package api_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"swarm/internal/api"
	"swarm/internal/app"
	"swarm/internal/platform/config"
)

func TestGitHubIssueOpenedAllowsUnsignedRequestWhenSecretUnset(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		GitHubClient:      "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
	})

	response := postIssue(t, application, nil)
	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want created: %s", response.Code, response.Body.String())
	}
}

func TestGitHubIssueOpenedRejectsInvalidSignatureWhenSecretSet(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:                ":0",
		StoreDriver:         "memory",
		QueueDriver:         "memory",
		MemoryDriver:        "memory",
		LLMProvider:         "fake",
		GitHubClient:        "fake",
		WorkspaceRoot:       t.TempDir(),
		RunEmbeddedWorker:   false,
		GitHubWebhookSecret: "secret",
	})

	response := postIssue(t, application, map[string]string{"X-Hub-Signature-256": "sha256=bad"})
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want unauthorized", response.Code)
	}
}

func TestGitHubIssueOpenedAcceptsValidSignatureWhenSecretSet(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:                ":0",
		StoreDriver:         "memory",
		QueueDriver:         "memory",
		MemoryDriver:        "memory",
		LLMProvider:         "fake",
		GitHubClient:        "fake",
		WorkspaceRoot:       t.TempDir(),
		RunEmbeddedWorker:   false,
		GitHubWebhookSecret: "secret",
	})

	body := issueBody()
	signature := signature("secret", body)
	request := httptest.NewRequest(http.MethodPost, "/mock/github/issues/opened", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Hub-Signature-256", signature)
	response := httptest.NewRecorder()

	api.NewServer(application).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want created: %s", response.Code, response.Body.String())
	}
}

func newTestApp(t *testing.T, cfg config.Config) *app.App {
	t.Helper()
	application, err := app.New(context.Background(), cfg)
	if err != nil {
		t.Fatalf("new app: %v", err)
	}
	t.Cleanup(func() {
		_ = application.Close()
	})
	return application
}

func postIssue(t *testing.T, application *app.App, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/mock/github/issues/opened", bytes.NewReader(issueBody()))
	request.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(response, request)
	return response
}

func issueBody() []byte {
	return []byte(`{"project_id":"proj_test","issue_number":1,"title":"Secure webhook","body":"Verify signatures."}`)
}

func signature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
