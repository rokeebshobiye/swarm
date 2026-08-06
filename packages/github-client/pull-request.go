package githubclient

// PullRequest represents a GitHub pull request.
type PullRequest struct {
	Repository RepositoryRef `json:"repository"`
	Number     int           `json:"number"`
	Title      string        `json:"title"`
	Body       string        `json:"body,omitempty"`
	Head       string        `json:"head"`
	Base       string        `json:"base"`
	URL        string        `json:"url"`
}

type CreatePullRequestRequest struct {
	Repository RepositoryRef `json:"repository"`
	Title      string        `json:"title"`
	Body       string        `json:"body"`
	Head       string        `json:"head"`
	Base       string        `json:"base"`
}
