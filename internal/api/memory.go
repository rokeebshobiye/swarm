package api

import (
	"net/http"

	"swarm/packages/memory"
)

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
