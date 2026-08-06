package githubclient

// Issue represents a GitHub issue.
type Issue struct {
	Repository RepositoryRef `json:"repository"`
	Number     int           `json:"number"`
	Title      string        `json:"title"`
	Body       string        `json:"body,omitempty"`
	URL        string        `json:"url,omitempty"`
}

type GetIssueRequest struct {
	Repository RepositoryRef `json:"repository"`
	Number     int           `json:"number"`
}

type CommentOnIssueRequest struct {
	Repository  RepositoryRef `json:"repository"`
	IssueNumber int           `json:"issue_number"`
	Body        string        `json:"body"`
}

type IssueComment struct {
	ID   string `json:"id"`
	URL  string `json:"url"`
	Body string `json:"body"`
}
