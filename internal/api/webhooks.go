package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"swarm/internal/orion"
)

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

// githubWebhook receives GitHub App webhook deliveries. The endpoint is
// repository-agnostic: repository access is controlled by the installed App.
func (s *Server) githubWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := readLimitedBody(w, r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := verifyGitHubSignature(s.app.Config.GitHubWebhookSecret, r.Header.Get("X-Hub-Signature-256"), body); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid signature"})
		return
	}

	eventName := strings.TrimSpace(r.Header.Get("X-GitHub-Event"))
	if eventName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "X-GitHub-Event header is required"})
		return
	}
	if eventName == "ping" {
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ok", "event": "ping"})
		return
	}
	if eventName != "issues" {
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ignored", "event": eventName})
		return
	}

	var payload githubIssuesWebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if payload.Action != "opened" {
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ignored", "event": eventName, "action": payload.Action})
		return
	}
	if payload.Issue.Number <= 0 || strings.TrimSpace(payload.Issue.Title) == "" || payload.Repository.FullName == "" || payload.Repository.CloneURL == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "issues payload is missing required issue or repository fields"})
		return
	}

	event := payload.event(r.Header.Get("X-GitHub-Delivery"))
	result, err := s.app.Orion.HandleGitHubIssueOpened(r.Context(), event)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

type githubIssuesWebhookPayload struct {
	Action string `json:"action"`
	Issue  struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
	} `json:"issue"`
	Repository struct {
		ID            int64  `json:"id"`
		FullName      string `json:"full_name"`
		Name          string `json:"name"`
		CloneURL      string `json:"clone_url"`
		DefaultBranch string `json:"default_branch"`
		Owner         struct {
			Login string `json:"login"`
		} `json:"owner"`
	} `json:"repository"`
}

func (p githubIssuesWebhookPayload) event(deliveryID string) orion.GitHubIssueEvent {
	projectID := "github/" + p.Repository.FullName
	repositoryID := strconv.FormatInt(p.Repository.ID, 10)
	return orion.GitHubIssueEvent{
		ProjectID:          projectID,
		RepositoryID:       repositoryID,
		Repository:         p.Repository.CloneURL,
		RepositoryFullName: p.Repository.FullName,
		GitHubOwner:        p.Repository.Owner.Login,
		GitHubRepository:   p.Repository.Name,
		BaseRef:            p.Repository.DefaultBranch,
		IssueNumber:        p.Issue.Number,
		Title:              p.Issue.Title,
		Body:               p.Issue.Body,
		URL:                p.Issue.HTMLURL,
		DeliveryID:         deliveryID,
	}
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
