package api

import "net/http"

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

func (s *Server) getWorkflowEvents(w http.ResponseWriter, r *http.Request) {
	events, err := s.app.Store.ListEventsByWorkflow(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": events})
}

func (s *Server) getWorkflowArtifacts(w http.ResponseWriter, r *http.Request) {
	artifacts, err := s.app.Store.ListArtifactsByWorkflow(r.Context(), r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"artifacts": artifacts})
}
