package api

import (
	"net/http"
	"os"
)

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
