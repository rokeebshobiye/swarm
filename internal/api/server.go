package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"swarm/internal/app"
	"swarm/internal/orion"
	"swarm/internal/workspace"
	"swarm/packages/memory"
)

type Server struct {
	app *app.App
	mux *http.ServeMux
}

func NewServer(app *app.App) *Server {
	server := &Server{app: app, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (s *Server) Handler() http.Handler {
	return securityHeaders(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /", s.redirectDashboard)
	s.mux.Handle("GET /dashboard/", s.dashboard())
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /operations", s.requireRole(roleViewer, s.operations))
	s.mux.HandleFunc("POST /mock/github/issues/opened", s.githubIssueOpened)
	s.mux.HandleFunc("GET /audit/events", s.requireRole(roleAdmin, s.auditEvents))
	s.mux.HandleFunc("POST /memory", s.requireRole(roleOperator, s.putMemory))
	s.mux.HandleFunc("GET /memory/search", s.requireRole(roleViewer, s.searchMemory))
	s.mux.HandleFunc("GET /workflows/{id}", s.requireRole(roleViewer, s.getWorkflow))
	s.mux.HandleFunc("GET /workflows/{id}/events", s.requireRole(roleViewer, s.getWorkflowEvents))
	s.mux.HandleFunc("GET /workflows/{id}/artifacts", s.requireRole(roleViewer, s.getWorkflowArtifacts))
	s.mux.HandleFunc("GET /tasks/{id}", s.requireRole(roleViewer, s.getTask))
	s.mux.HandleFunc("GET /tasks/{id}/events", s.requireRole(roleViewer, s.getTaskEvents))
	s.mux.HandleFunc("GET /tasks/{id}/runs", s.requireRole(roleViewer, s.getTaskRuns))
	s.mux.HandleFunc("GET /tasks/{id}/artifacts", s.requireRole(roleViewer, s.getTaskArtifacts))
	s.mux.HandleFunc("POST /workspaces/analyze", s.requireRole(roleOperator, s.analyzeWorkspace))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"store_driver":    s.app.Config.StoreDriver,
		"queue_driver":    s.app.Config.QueueDriver,
		"memory_driver":   s.app.Config.MemoryDriver,
		"llm_provider":    s.app.Config.LLMProvider,
		"embedded_worker": s.app.Config.RunEmbeddedWorker,
		"workspace_root":  s.app.Workspace.Root(),
	})
}

func (s *Server) redirectDashboard(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/dashboard/", http.StatusFound)
}

func (s *Server) dashboard() http.Handler {
	root := os.Getenv("DASHBOARD_ROOT")
	if root == "" {
		root = dashboardRoot()
	}
	return http.StripPrefix("/dashboard/", http.FileServer(http.Dir(root)))
}

func dashboardRoot() string {
	candidates := []string{
		"apps/dashboard",
		"../../apps/dashboard",
		"../../../apps/dashboard",
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "apps/dashboard"
}

func (s *Server) operations(w http.ResponseWriter, r *http.Request) {
	limit := 25
	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	workflows, err := s.app.Store.ListWorkflows(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	operations := make([]map[string]any, 0, len(workflows))
	statusCounts := map[string]int{}
	agentCounts := map[string]int{}
	taskCounts := map[string]int{}
	for _, workflow := range workflows {
		tasks, err := s.app.Store.ListTasksByWorkflow(r.Context(), workflow.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		statusCounts[workflow.Status]++
		for _, task := range tasks {
			agentCounts[task.Agent]++
			taskCounts[task.Status]++
		}
		operations = append(operations, map[string]any{
			"workflow": workflow,
			"tasks":    tasks,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"operations":    operations,
		"status_counts": statusCounts,
		"agent_counts":  agentCounts,
		"task_counts":   taskCounts,
	})
}

func (s *Server) githubIssueOpened(w http.ResponseWriter, r *http.Request) {
	body, err := readLimitedBody(w, r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := verifyGitHubSignature(s.app.Config.GitHubWebhookSecret, r.Header.Get("X-Hub-Signature-256"), body); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid webhook signature"})
		return
	}

	var event orion.GitHubIssueEvent
	if err := json.Unmarshal(body, &event); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	result, err := s.app.Orion.HandleGitHubIssueOpened(r.Context(), event)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func (s *Server) getWorkflow(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	workflow, err := s.app.Store.GetWorkflow(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "workflow not found"})
		return
	}
	tasks, _ := s.app.Store.ListTasksByWorkflow(r.Context(), workflow.ID)
	writeJSON(w, http.StatusOK, map[string]any{"workflow": workflow, "tasks": tasks})
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	task, err := s.app.Store.GetTask(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "task not found"})
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *Server) getWorkflowEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.app.Store.ListEventsByWorkflow(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) getTaskEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.app.Store.ListEventsByTask(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) getTaskRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := s.app.Store.ListAgentRunsByTask(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": runs})
}

func (s *Server) getWorkflowArtifacts(w http.ResponseWriter, r *http.Request) {
	artifacts, err := s.app.Store.ListArtifactsByWorkflow(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": artifacts})
}

func (s *Server) getTaskArtifacts(w http.ResponseWriter, r *http.Request) {
	artifacts, err := s.app.Store.ListArtifactsByTask(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": artifacts})
}

type analyzeWorkspaceRequest struct {
	WorkflowID string `json:"workflow_id"`
	Repository string `json:"repository"`
	Branch     string `json:"branch,omitempty"`
}

func (s *Server) analyzeWorkspace(w http.ResponseWriter, r *http.Request) {
	var request analyzeWorkspaceRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	ws, err := s.app.Workspace.Checkout(r.Context(), workspace.CheckoutRequest{
		WorkflowID: request.WorkflowID,
		Repository: request.Repository,
		Branch:     request.Branch,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	analysis, err := workspace.NewAnalyzer().Analyze(r.Context(), ws)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"workspace": ws, "analysis": analysis})
}

func (s *Server) auditEvents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"events": s.app.Tools.AuditEvents()})
}

func (s *Server) putMemory(w http.ResponseWriter, r *http.Request) {
	var request memory.PutRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	record, err := s.app.Memory.Put(r.Context(), request)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

func (s *Server) searchMemory(w http.ResponseWriter, r *http.Request) {
	request := memory.SearchRequest{
		ProjectID:    r.URL.Query().Get("project_id"),
		RepositoryID: r.URL.Query().Get("repository_id"),
		Scope:        memory.Scope(r.URL.Query().Get("scope")),
		Query:        r.URL.Query().Get("q"),
		Limit:        10,
	}
	results, err := s.app.Memory.Search(r.Context(), request)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	body, err := readLimitedBody(w, r, 1<<20)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}

func readLimitedBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	defer r.Body.Close()
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		return nil, err
	}
	return body, nil
}

func verifyGitHubSignature(secret string, signatureHeader string, body []byte) error {
	if strings.TrimSpace(secret) == "" {
		return nil
	}
	const prefix = "sha256="
	if !strings.HasPrefix(signatureHeader, prefix) {
		return errors.New("missing sha256 signature")
	}
	signature, err := hex.DecodeString(strings.TrimPrefix(signatureHeader, prefix))
	if err != nil {
		return err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return errors.New("signature mismatch")
	}
	return nil
}

type role int

const (
	roleViewer role = iota + 1
	roleOperator
	roleAdmin
)

func (s *Server) requireRole(required role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authConfigured() {
			next(w, r)
			return
		}

		token := bearerToken(r.Header.Get("Authorization"))
		if token == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="agent-platform"`)
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
			return
		}
		actual, ok := s.roleForToken(token)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
			return
		}
		if actual < required {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient role"})
			return
		}
		next(w, r)
	}
}

func (s *Server) authConfigured() bool {
	return len(s.app.Config.APIAdminTokens)+len(s.app.Config.APIOperatorTokens)+len(s.app.Config.APIViewerTokens) > 0
}

func (s *Server) roleForToken(token string) (role, bool) {
	switch {
	case tokenInList(token, s.app.Config.APIAdminTokens):
		return roleAdmin, true
	case tokenInList(token, s.app.Config.APIOperatorTokens):
		return roleOperator, true
	case tokenInList(token, s.app.Config.APIViewerTokens):
		return roleViewer, true
	default:
		return 0, false
	}
}

func tokenInList(token string, values []string) bool {
	if token == "" {
		return false
	}
	for _, value := range values {
		if subtle.ConstantTimeCompare([]byte(token), []byte(value)) == 1 {
			return true
		}
	}
	return false
}

func bearerToken(header string) string {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://cdn.jsdelivr.net; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}
