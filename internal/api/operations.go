package api

import (
	"net/http"
	"strconv"
)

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

func (s *Server) auditEvents(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"events": s.app.Tools.AuditEvents()})
}
