package githubtoken

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	githubclient "swarm/packages/github-client"
)

const defaultBaseURL = "https://api.github.com"

type Config struct {
	Token   string
	BaseURL string
}

type Client struct {
	token      string
	baseURL    string
	httpClient *http.Client
}

func New(config Config) (*Client, error) {
	if strings.TrimSpace(config.Token) == "" {
		return nil, errors.New("github token is required")
	}
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{token: config.Token, baseURL: baseURL, httpClient: http.DefaultClient}, nil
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
	return githubclient.Repository{Owner: response.Owner.Login, Name: response.Name, DefaultBranch: response.DefaultBranch, CloneURL: response.CloneURL}, nil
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
	return githubclient.Issue{Repository: request.Repository, Number: response.Number, Title: response.Title, Body: response.Body, URL: response.HTMLURL}, nil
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
	var response struct {
		Ref    string `json:"ref"`
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("%s/git/refs", repositoryPath(request.Repository)), map[string]string{
		"ref": "refs/heads/" + request.NewBranch,
		"sha": base.Object.SHA,
	}, &response); err != nil {
		return githubclient.BranchRef{}, err
	}
	return githubclient.BranchRef{Repository: request.Repository, Name: strings.TrimPrefix(response.Ref, "refs/heads/"), SHA: response.Object.SHA}, nil
}

func (c *Client) CreateCommit(ctx context.Context, request githubclient.CreateCommitRequest) (githubclient.Commit, error) {
	var latest githubclient.Commit
	for _, file := range request.Files {
		sha, err := c.contentSHA(ctx, request.Repository, request.Branch, file.Path)
		if err != nil {
			return githubclient.Commit{}, err
		}
		body := map[string]any{
			"message": request.Message,
			"content": base64.StdEncoding.EncodeToString([]byte(file.Content)),
			"branch":  request.Branch,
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
		if err := c.request(ctx, http.MethodPut, fmt.Sprintf("%s/contents/%s", repositoryPath(request.Repository), escapePath(file.Path)), body, &response); err != nil {
			return githubclient.Commit{}, err
		}
		latest = githubclient.Commit{SHA: response.Commit.SHA, Message: response.Commit.Message}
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
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("%s/pulls", repositoryPath(request.Repository)), map[string]string{
		"title": request.Title,
		"body":  request.Body,
		"head":  request.Head,
		"base":  request.Base,
	}, &response); err != nil {
		return githubclient.PullRequest{}, err
	}
	return githubclient.PullRequest{Repository: request.Repository, Number: response.Number, Title: response.Title, Body: response.Body, Head: response.Head.Ref, Base: response.Base.Ref, URL: response.HTMLURL}, nil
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
	return githubclient.IssueComment{ID: strconv.FormatInt(response.ID, 10), URL: response.HTMLURL, Body: response.Body}, nil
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
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+apiPath, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", "swarm-local-smoke-test")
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

type APIError struct {
	StatusCode int
	Body       string
}

func (e APIError) Error() string {
	return fmt.Sprintf("github api returned %d: %s", e.StatusCode, e.Body)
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
