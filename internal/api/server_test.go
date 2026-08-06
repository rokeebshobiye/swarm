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
	githubfake "swarm/packages/github-client/fake"
)

func TestGitHubIssueOpenedAllowsUnsignedRequestWhenSecretUnset(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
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

func TestGitHubWebhookNormalizesOpenedIssueAcrossRepositories(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:                ":0",
		StoreDriver:         "memory",
		QueueDriver:         "memory",
		MemoryDriver:        "memory",
		LLMProvider:         "fake",
		WorkspaceRoot:       t.TempDir(),
		RunEmbeddedWorker:   false,
		GitHubWebhookSecret: "secret",
	})

	body := []byte(`{"action":"opened","issue":{"number":17,"title":"Ship webhook intake","body":"Listen to issues across repositories.","html_url":"https://github.com/acme/demo/issues/17"},"repository":{"id":12345,"full_name":"acme/demo","name":"demo","clone_url":"https://github.com/acme/demo.git","default_branch":"main","owner":{"login":"acme"}}}`)
	request := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-GitHub-Event", "issues")
	request.Header.Set("X-GitHub-Delivery", "delivery-17")
	request.Header.Set("X-Hub-Signature-256", signature("secret", body))
	response := httptest.NewRecorder()

	api.NewServer(application).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want accepted: %s", response.Code, response.Body.String())
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"project_id":"github/acme/demo"`)) {
		t.Fatal("response did not include repository-scoped project")
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"delivery_id":"delivery-17"`)) {
		t.Fatal("response did not include GitHub delivery id")
	}
}

func TestGitHubWebhookIgnoresNonOpenedIssueActions(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:                ":0",
		StoreDriver:         "memory",
		QueueDriver:         "memory",
		MemoryDriver:        "memory",
		LLMProvider:         "fake",
		WorkspaceRoot:       t.TempDir(),
		RunEmbeddedWorker:   false,
		GitHubWebhookSecret: "secret",
	})

	body := []byte(`{"action":"closed","issue":{"number":17,"title":"Closed issue"},"repository":{"full_name":"acme/demo"}}`)
	request := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(body))
	request.Header.Set("X-GitHub-Event", "issues")
	request.Header.Set("X-Hub-Signature-256", signature("secret", body))
	response := httptest.NewRecorder()

	api.NewServer(application).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want accepted: %s", response.Code, response.Body.String())
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"status":"ignored"`)) {
		t.Fatal("response did not report ignored action")
	}
}

func TestGitHubWebhookRequiresEventHeader(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
	})

	request := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader([]byte(`{}`)))
	response := httptest.NewRecorder()

	api.NewServer(application).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want bad request: %s", response.Code, response.Body.String())
	}
}

func TestProtectedEndpointRequiresBearerTokenWhenConfigured(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
		APIViewerTokens:   []string{"viewer-token"},
	})

	request := httptest.NewRequest(http.MethodGet, "/memory/search?project_id=proj&q=test", nil)
	response := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want unauthorized", response.Code)
	}
}

func TestViewerCanReadButCannotWrite(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
		APIViewerTokens:   []string{"viewer-token"},
	})

	readRequest := httptest.NewRequest(http.MethodGet, "/memory/search?project_id=proj&q=test", nil)
	readRequest.Header.Set("Authorization", "Bearer viewer-token")
	readResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(readResponse, readRequest)
	if readResponse.Code != http.StatusOK {
		t.Fatalf("read status = %d, want ok: %s", readResponse.Code, readResponse.Body.String())
	}

	writeRequest := httptest.NewRequest(http.MethodPost, "/memory", bytes.NewReader([]byte(`{"project_id":"proj","content":"secret"}`)))
	writeRequest.Header.Set("Authorization", "Bearer viewer-token")
	writeResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(writeResponse, writeRequest)
	if writeResponse.Code != http.StatusForbidden {
		t.Fatalf("write status = %d, want forbidden", writeResponse.Code)
	}
}

func TestOperatorCanWriteMemoryButCannotReadAuditLog(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
		APIOperatorTokens: []string{"operator-token"},
	})

	writeRequest := httptest.NewRequest(http.MethodPost, "/memory", bytes.NewReader([]byte(`{"project_id":"proj","content":"memory"}`)))
	writeRequest.Header.Set("Authorization", "Bearer operator-token")
	writeResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(writeResponse, writeRequest)
	if writeResponse.Code != http.StatusCreated {
		t.Fatalf("write status = %d, want created: %s", writeResponse.Code, writeResponse.Body.String())
	}

	auditRequest := httptest.NewRequest(http.MethodGet, "/audit/events", nil)
	auditRequest.Header.Set("Authorization", "Bearer operator-token")
	auditResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(auditResponse, auditRequest)
	if auditResponse.Code != http.StatusForbidden {
		t.Fatalf("audit status = %d, want forbidden", auditResponse.Code)
	}
}

func TestAdminCanReadAuditLog(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
		APIAdminTokens:    []string{"admin-token"},
	})

	request := httptest.NewRequest(http.MethodGet, "/audit/events", nil)
	request.Header.Set("Authorization", "Bearer admin-token")
	response := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want ok: %s", response.Code, response.Body.String())
	}
}

func TestDashboardRedirectAndStaticApp(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
	})

	redirectRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	redirectResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(redirectResponse, redirectRequest)
	if redirectResponse.Code != http.StatusFound {
		t.Fatalf("redirect status = %d, want found", redirectResponse.Code)
	}

	appRequest := httptest.NewRequest(http.MethodGet, "/dashboard/", nil)
	appResponse := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(appResponse, appRequest)
	if appResponse.Code != http.StatusOK {
		t.Fatalf("app status = %d, want ok", appResponse.Code)
	}
	if !bytes.Contains(appResponse.Body.Bytes(), []byte("Command Center")) {
		t.Fatal("dashboard app content not found")
	}
}

func TestOperationsEndpointReturnsWorkflowTasks(t *testing.T) {
	application := newTestApp(t, config.Config{
		Port:              ":0",
		StoreDriver:       "memory",
		QueueDriver:       "memory",
		MemoryDriver:      "memory",
		LLMProvider:       "fake",
		WorkspaceRoot:     t.TempDir(),
		RunEmbeddedWorker: false,
		APIViewerTokens:   []string{"viewer-token"},
	})
	_ = postIssue(t, application, nil)

	request := httptest.NewRequest(http.MethodGet, "/operations", nil)
	request.Header.Set("Authorization", "Bearer viewer-token")
	response := httptest.NewRecorder()
	api.NewServer(application).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want ok: %s", response.Code, response.Body.String())
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"operations"`)) {
		t.Fatal("operations response missing operations")
	}
	if !bytes.Contains(response.Body.Bytes(), []byte(`"tasks"`)) {
		t.Fatal("operations response missing tasks")
	}
}

func newTestApp(t *testing.T, cfg config.Config) *app.App {
	t.Helper()
	application, err := app.NewWithGitHubClient(context.Background(), cfg, githubfake.NewClient())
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
