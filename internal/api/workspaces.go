package api

import (
	"net/http"

	"swarm/internal/workspace"
)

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
