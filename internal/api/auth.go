package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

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
