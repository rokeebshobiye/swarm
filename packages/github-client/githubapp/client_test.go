package githubapp

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	githubclient "swarm/packages/github-client"
)

func TestClientCreatesPullRequestWithInstallationToken(t *testing.T) {
	privateKey := testPrivateKey(t)
	var tokenRequests int
	var pullRequests int

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/456/access_tokens":
			tokenRequests++
			if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				t.Fatalf("token request authorization header = %q", r.Header.Get("Authorization"))
			}
			writeJSON(t, w, map[string]any{
				"token":      "installation-token",
				"expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			})
		case r.Method == http.MethodPost && r.URL.Path == "/repos/stacklab/swarm/pulls":
			pullRequests++
			if r.Header.Get("Authorization") != "Bearer installation-token" {
				t.Fatalf("api authorization header = %q", r.Header.Get("Authorization"))
			}
			var body githubclient.CreatePullRequestRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Head != "agent/change" || body.Base != "main" {
				t.Fatalf("body head/base = %s/%s, want agent/change/main", body.Head, body.Base)
			}
			writeJSON(t, w, map[string]any{
				"number":   7,
				"title":    body.Title,
				"body":     body.Body,
				"head":     map[string]string{"ref": body.Head},
				"base":     map[string]string{"ref": body.Base},
				"html_url": "https://github.com/stacklab/swarm/pull/7",
			})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	client, err := New(Config{
		AppID:          "123",
		InstallationID: "456",
		PrivateKeyPEM:  privateKey,
		BaseURL:        server.URL,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	pr, err := client.CreatePullRequest(context.Background(), githubclient.CreatePullRequestRequest{
		Repository: githubclient.RepositoryRef{Owner: "stacklab", Name: "swarm"},
		Title:      "Implement issue",
		Body:       "Body",
		Head:       "agent/change",
		Base:       "main",
	})
	if err != nil {
		t.Fatalf("create pull request: %v", err)
	}
	if pr.Number != 7 || pr.URL != "https://github.com/stacklab/swarm/pull/7" {
		t.Fatalf("pull request = %+v", pr)
	}
	if tokenRequests != 1 {
		t.Fatalf("token requests = %d, want 1", tokenRequests)
	}
	if pullRequests != 1 {
		t.Fatalf("pull requests = %d, want 1", pullRequests)
	}
}

func TestClientCreatesBranchAndCommit(t *testing.T) {
	privateKey := testPrivateKey(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/app/installations/456/access_tokens":
			writeJSON(t, w, map[string]any{
				"token":      "installation-token",
				"expires_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			})
		case r.Method == http.MethodGet && r.URL.Path == "/repos/stacklab/swarm/git/ref/heads/main":
			writeJSON(t, w, map[string]any{"object": map[string]string{"sha": "base-sha"}})
		case r.Method == http.MethodPost && r.URL.Path == "/repos/stacklab/swarm/git/refs":
			writeJSON(t, w, map[string]any{"ref": "refs/heads/agent/change", "object": map[string]string{"sha": "base-sha"}})
		case r.Method == http.MethodGet && r.URL.Path == "/repos/stacklab/swarm/contents/docs/result.md":
			http.NotFound(w, r)
		case r.Method == http.MethodPut && r.URL.Path == "/repos/stacklab/swarm/contents/docs/result.md":
			writeJSON(t, w, map[string]any{"commit": map[string]string{"sha": "commit-sha", "message": "Update file"}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	client, err := New(Config{
		AppID:          "123",
		InstallationID: "456",
		PrivateKeyPEM:  privateKey,
		BaseURL:        server.URL,
	})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	branch, err := client.CreateBranch(context.Background(), githubclient.CreateBranchRequest{
		Repository: githubclient.RepositoryRef{Owner: "stacklab", Name: "swarm"},
		BaseBranch: "main",
		NewBranch:  "agent/change",
	})
	if err != nil {
		t.Fatalf("create branch: %v", err)
	}
	if branch.Name != "agent/change" {
		t.Fatalf("branch name = %q, want agent/change", branch.Name)
	}

	commit, err := client.CreateCommit(context.Background(), githubclient.CreateCommitRequest{
		Repository: githubclient.RepositoryRef{Owner: "stacklab", Name: "swarm"},
		Branch:     "agent/change",
		Message:    "Update file",
		Files:      []githubclient.CommitFile{{Path: "docs/result.md", Content: "content"}},
	})
	if err != nil {
		t.Fatalf("create commit: %v", err)
	}
	if commit.SHA != "commit-sha" {
		t.Fatalf("commit sha = %q, want commit-sha", commit.SHA)
	}
}

func testPrivateKey(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Fatalf("encode json: %v", err)
	}
}
