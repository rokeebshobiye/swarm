package githubclient

import "context"

// Repository identifies a GitHub repository.
type Repository struct {
	Owner         string `json:"owner"`
	Name          string `json:"name"`
	DefaultBranch string `json:"default_branch,omitempty"`
	CloneURL      string `json:"clone_url,omitempty"`
}

type RepositoryRef struct {
	Owner string `json:"owner"`
	Name  string `json:"name"`
}

type BranchRef struct {
	Repository RepositoryRef `json:"repository"`
	Name       string        `json:"name"`
	SHA        string        `json:"sha,omitempty"`
}

type CommitFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type CreateBranchRequest struct {
	Repository RepositoryRef `json:"repository"`
	BaseBranch string        `json:"base_branch"`
	NewBranch  string        `json:"new_branch"`
}

type CreateCommitRequest struct {
	Repository RepositoryRef `json:"repository"`
	Branch     string        `json:"branch"`
	Message    string        `json:"message"`
	Files      []CommitFile  `json:"files"`
}

type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

type Client interface {
	GetRepository(context.Context, RepositoryRef) (Repository, error)
	GetIssue(context.Context, GetIssueRequest) (Issue, error)
	CreateBranch(context.Context, CreateBranchRequest) (BranchRef, error)
	CreateCommit(context.Context, CreateCommitRequest) (Commit, error)
	CreatePullRequest(context.Context, CreatePullRequestRequest) (PullRequest, error)
	CommentOnIssue(context.Context, CommentOnIssueRequest) (IssueComment, error)
}
