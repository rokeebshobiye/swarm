package githubapp

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	githubclient "swarm/packages/github-client"
)

const defaultBaseURL = "https://api.github.com"

type Config struct {
	AppID          string
	InstallationID string
	PrivateKeyPEM  string
	BaseURL        string
}

type Client struct {
	appID          string
	installationID string
	privateKey     *rsa.PrivateKey
	baseURL        string
	httpClient     *http.Client

	tokenMu sync.Mutex
	token   installationToken
}

type installationToken struct {
	Value     string
	ExpiresAt time.Time
}

func New(config Config) (*Client, error) {
	if strings.TrimSpace(config.AppID) == "" {
		return nil, errors.New("github app id is required")
	}
	if strings.TrimSpace(config.InstallationID) == "" {
		return nil, errors.New("github app installation id is required")
	}
	privateKey, err := parsePrivateKey(config.PrivateKeyPEM)
	if err != nil {
		return nil, err
	}
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		appID:          config.AppID,
		installationID: config.InstallationID,
		privateKey:     privateKey,
		baseURL:        baseURL,
		httpClient:     http.DefaultClient,
	}, nil
}

func (c *Client) GetRepository(ctx context.Context, ref githubclient.RepositoryRef) (githubclient.Repository, error) {
	var response struct {
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
		Name          string `json:"name"`
		DefaultBranch string `json:"default_branch"`
		CloneURL      string `json:"clone_url"`
	}
	if err := c.request(ctx, http.MethodGet, repositoryPath(ref), nil, &response); err != nil {
		return githubclient.Repository{}, err
	}
	return githubclient.Repository{
		Owner:         response.Owner.Login,
		Name:          response.Name,
		DefaultBranch: response.DefaultBranch,
		CloneURL:      response.CloneURL,
	}, nil
}

func (c *Client) GetIssue(ctx context.Context, request githubclient.GetIssueRequest) (githubclient.Issue, error) {
	var response struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		Body    string `json:"body"`
		HTMLURL string `json:"html_url"`
	}
	if err := c.request(ctx, http.MethodGet, fmt.Sprintf("%s/issues/%d", repositoryPath(request.Repository), request.Number), nil, &response); err != nil {
		return githubclient.Issue{}, err
	}
	return githubclient.Issue{
		Repository: request.Repository,
		Number:     response.Number,
		Title:      response.Title,
		Body:       response.Body,
		URL:        response.HTMLURL,
	}, nil
}

func (c *Client) CreateBranch(ctx context.Context, request githubclient.CreateBranchRequest) (githubclient.BranchRef, error) {
	var base struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	baseBranch := strings.TrimPrefix(request.BaseBranch, "refs/heads/")
	if err := c.request(ctx, http.MethodGet, fmt.Sprintf("%s/git/ref/heads/%s", repositoryPath(request.Repository), url.PathEscape(baseBranch)), nil, &base); err != nil {
		return githubclient.BranchRef{}, err
	}

	body := map[string]string{
		"ref": "refs/heads/" + request.NewBranch,
		"sha": base.Object.SHA,
	}
	var response struct {
		Ref    string `json:"ref"`
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("%s/git/refs", repositoryPath(request.Repository)), body, &response); err != nil {
		return githubclient.BranchRef{}, err
	}
	return githubclient.BranchRef{
		Repository: request.Repository,
		Name:       strings.TrimPrefix(response.Ref, "refs/heads/"),
		SHA:        response.Object.SHA,
	}, nil
}

// AccessToken returns a cached GitHub App installation token for repository
// operations that happen outside the REST client, such as git clone.
func (c *Client) AccessToken(ctx context.Context) (string, error) {
	return c.installationAccessToken(ctx)
}

func (c *Client) CreateCommit(ctx context.Context, request githubclient.CreateCommitRequest) (githubclient.Commit, error) {
	var latest githubclient.Commit
	for _, file := range request.Files {
		commit, err := c.putFile(ctx, request.Repository, request.Branch, request.Message, file)
		if err != nil {
			return githubclient.Commit{}, err
		}
		latest = commit
	}
	return latest, nil
}

func (c *Client) CreatePullRequest(ctx context.Context, request githubclient.CreatePullRequestRequest) (githubclient.PullRequest, error) {
	var response struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		Head   struct {
			Ref string `json:"ref"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		HTMLURL string `json:"html_url"`
	}
	body := map[string]string{
		"title": request.Title,
		"body":  request.Body,
		"head":  request.Head,
		"base":  request.Base,
	}
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("%s/pulls", repositoryPath(request.Repository)), body, &response); err != nil {
		return githubclient.PullRequest{}, err
	}
	return githubclient.PullRequest{
		Repository: request.Repository,
		Number:     response.Number,
		Title:      response.Title,
		Body:       response.Body,
		Head:       response.Head.Ref,
		Base:       response.Base.Ref,
		URL:        response.HTMLURL,
	}, nil
}

func (c *Client) CommentOnIssue(ctx context.Context, request githubclient.CommentOnIssueRequest) (githubclient.IssueComment, error) {
	var response struct {
		ID      int64  `json:"id"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
	}
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("%s/issues/%d/comments", repositoryPath(request.Repository), request.IssueNumber), map[string]string{"body": request.Body}, &response); err != nil {
		return githubclient.IssueComment{}, err
	}
	return githubclient.IssueComment{
		ID:   strconv.FormatInt(response.ID, 10),
		URL:  response.HTMLURL,
		Body: response.Body,
	}, nil
}

func (c *Client) putFile(ctx context.Context, repository githubclient.RepositoryRef, branch string, message string, file githubclient.CommitFile) (githubclient.Commit, error) {
	sha, err := c.contentSHA(ctx, repository, branch, file.Path)
	if err != nil {
		return githubclient.Commit{}, err
	}
	body := map[string]any{
		"message": message,
		"content": base64.StdEncoding.EncodeToString([]byte(file.Content)),
		"branch":  branch,
	}
	if sha != "" {
		body["sha"] = sha
	}
	var response struct {
		Commit struct {
			SHA     string `json:"sha"`
			Message string `json:"message"`
		} `json:"commit"`
	}
	if err := c.request(ctx, http.MethodPut, fmt.Sprintf("%s/contents/%s", repositoryPath(repository), escapePath(file.Path)), body, &response); err != nil {
		return githubclient.Commit{}, err
	}
	return githubclient.Commit{SHA: response.Commit.SHA, Message: response.Commit.Message}, nil
}

func (c *Client) contentSHA(ctx context.Context, repository githubclient.RepositoryRef, branch string, filePath string) (string, error) {
	var response struct {
		SHA string `json:"sha"`
	}
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("%s/contents/%s?ref=%s", repositoryPath(repository), escapePath(filePath), url.QueryEscape(branch)), nil, &response)
	if err != nil {
		var apiErr APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			return "", nil
		}
		return "", err
	}
	return response.SHA, nil
}

func (c *Client) request(ctx context.Context, method string, apiPath string, body any, out any) error {
	token, err := c.installationAccessToken(ctx)
	if err != nil {
		return err
	}
	return c.requestWithToken(ctx, method, apiPath, token, body, out)
}

func (c *Client) requestWithToken(ctx context.Context, method string, apiPath string, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
	}
	requestURL := c.baseURL + apiPath
	req, err := http.NewRequestWithContext(ctx, method, requestURL, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return APIError{StatusCode: resp.StatusCode, Body: string(responseBody)}
	}
	if out == nil || len(responseBody) == 0 {
		return nil
	}
	return json.Unmarshal(responseBody, out)
}

func (c *Client) installationAccessToken(ctx context.Context) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	if c.token.Value != "" && time.Now().Add(5*time.Minute).Before(c.token.ExpiresAt) {
		return c.token.Value, nil
	}
	jwt, err := c.jwt(time.Now())
	if err != nil {
		return "", err
	}
	var response struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	err = c.requestWithToken(ctx, http.MethodPost, fmt.Sprintf("/app/installations/%s/access_tokens", c.installationID), jwt, nil, &response)
	if err != nil {
		return "", err
	}
	c.token = installationToken{Value: response.Token, ExpiresAt: response.ExpiresAt}
	return c.token.Value, nil
}

func (c *Client) jwt(now time.Time) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-1 * time.Minute).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": c.appID,
	})
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

type APIError struct {
	StatusCode int
	Body       string
}

func (e APIError) Error() string {
	return fmt.Sprintf("github api returned %d: %s", e.StatusCode, e.Body)
}

func parsePrivateKey(value string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(value))
	if block == nil {
		return nil, errors.New("github app private key must be PEM encoded")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse github app private key: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("github app private key must be RSA")
	}
	return key, nil
}

func repositoryPath(ref githubclient.RepositoryRef) string {
	return fmt.Sprintf("/repos/%s/%s", url.PathEscape(ref.Owner), url.PathEscape(ref.Name))
}

func escapePath(value string) string {
	parts := strings.Split(value, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}
