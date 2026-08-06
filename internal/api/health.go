package api

import "net/http"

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
