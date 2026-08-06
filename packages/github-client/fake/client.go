package fake

import (
	"context"
	"fmt"

	githubclient "swarm/packages/github-client"
)

type Client struct {
	Repositories map[githubclient.RepositoryRef]githubclient.Repository
	Issues       map[string]githubclient.Issue
	Branches     []githubclient.BranchRef
	Commits      []githubclient.Commit
	PullRequests []githubclient.PullRequest
	Comments     []githubclient.IssueComment
}

func NewClient() *Client {
	return &Client{
		Repositories: map[githubclient.RepositoryRef]githubclient.Repository{},
		Issues:       map[string]githubclient.Issue{},
		Branches:     []githubclient.BranchRef{},
		Commits:      []githubclient.Commit{},
		PullRequests: []githubclient.PullRequest{},
		Comments:     []githubclient.IssueComment{},
	}
}

func (c *Client) GetRepository(_ context.Context, ref githubclient.RepositoryRef) (githubclient.Repository, error) {
	repository, ok := c.Repositories[ref]
	if !ok {
		repository = githubclient.Repository{
			Owner:         ref.Owner,
			Name:          ref.Name,
			DefaultBranch: "main",
			CloneURL:      fmt.Sprintf("https://github.com/%s/%s.git", ref.Owner, ref.Name),
		}
		c.Repositories[ref] = repository
	}
	return repository, nil
}

func (c *Client) GetIssue(_ context.Context, request githubclient.GetIssueRequest) (githubclient.Issue, error) {
	key := issueKey(request.Repository, request.Number)
	issue, ok := c.Issues[key]
	if !ok {
		return githubclient.Issue{}, fmt.Errorf("issue %s not found", key)
	}
	return issue, nil
}

func (c *Client) CreateBranch(_ context.Context, request githubclient.CreateBranchRequest) (githubclient.BranchRef, error) {
	branch := githubclient.BranchRef{
		Repository: request.Repository,
		Name:       request.NewBranch,
		SHA:        "fake-branch-sha",
	}
	c.Branches = append(c.Branches, branch)
	return branch, nil
}

func (c *Client) CreateCommit(_ context.Context, request githubclient.CreateCommitRequest) (githubclient.Commit, error) {
	commit := githubclient.Commit{
		SHA:     fmt.Sprintf("fake-commit-%d", len(c.Commits)+1),
		Message: request.Message,
	}
	c.Commits = append(c.Commits, commit)
	return commit, nil
}

func (c *Client) CreatePullRequest(_ context.Context, request githubclient.CreatePullRequestRequest) (githubclient.PullRequest, error) {
	pr := githubclient.PullRequest{
		Repository: request.Repository,
		Number:     len(c.PullRequests) + 1,
		Title:      request.Title,
		Body:       request.Body,
		Head:       request.Head,
		Base:       request.Base,
		URL:        fmt.Sprintf("https://github.com/%s/%s/pull/%d", request.Repository.Owner, request.Repository.Name, len(c.PullRequests)+1),
	}
	c.PullRequests = append(c.PullRequests, pr)
	return pr, nil
}

func (c *Client) CommentOnIssue(_ context.Context, request githubclient.CommentOnIssueRequest) (githubclient.IssueComment, error) {
	comment := githubclient.IssueComment{
		ID:   fmt.Sprintf("fake-comment-%d", len(c.Comments)+1),
		URL:  fmt.Sprintf("https://github.com/%s/%s/issues/%d#issuecomment-%d", request.Repository.Owner, request.Repository.Name, request.IssueNumber, len(c.Comments)+1),
		Body: request.Body,
	}
	c.Comments = append(c.Comments, comment)
	return comment, nil
}

func issueKey(repository githubclient.RepositoryRef, number int) string {
	return fmt.Sprintf("%s/%s#%d", repository.Owner, repository.Name, number)
}
