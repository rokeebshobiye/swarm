package api

import (
	"net/http"

	"swarm/internal/app"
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
	s.mux.HandleFunc("POST /webhooks/github", s.githubWebhook)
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
