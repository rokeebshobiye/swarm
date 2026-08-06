package api

import (
	"encoding/json"
	"net/http"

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
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("POST /mock/github/issues/opened", s.githubIssueOpened)
	s.mux.HandleFunc("GET /audit/events", s.auditEvents)
	s.mux.HandleFunc("POST /memory", s.putMemory)
	s.mux.HandleFunc("GET /memory/search", s.searchMemory)
	s.mux.HandleFunc("GET /workflows/{id}", s.getWorkflow)
	s.mux.HandleFunc("GET /workflows/{id}/events", s.getWorkflowEvents)
	s.mux.HandleFunc("GET /workflows/{id}/artifacts", s.getWorkflowArtifacts)
	s.mux.HandleFunc("GET /tasks/{id}", s.getTask)
	s.mux.HandleFunc("GET /tasks/{id}/events", s.getTaskEvents)
	s.mux.HandleFunc("GET /tasks/{id}/runs", s.getTaskRuns)
	s.mux.HandleFunc("GET /tasks/{id}/artifacts", s.getTaskArtifacts)
	s.mux.HandleFunc("POST /workspaces/analyze", s.analyzeWorkspace)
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

func (s *Server) githubIssueOpened(w http.ResponseWriter, r *http.Request) {
	var event orion.GitHubIssueEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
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
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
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
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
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
