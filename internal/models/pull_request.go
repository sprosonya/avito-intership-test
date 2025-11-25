package models

import (
	"context"
	"time"
)

type PullRequest struct {
	ID                string     `json:"pull_request_id"`
	Name              string     `json:"pull_request_name"`
	AuthorID          string     `json:"author_id"`
	Status            string     `json:"status"`
	AssignedReviewers []string   `json:"assigned_reviewers"`
	CreatedAt         *time.Time `json:"created_at,omitempty"`
	MergedAt          *time.Time `json:"merged_at,omitempty"`
}

type PRCreateRequest struct {
	PullRequestID   string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID        string `json:"author_id"`
}

type PullRequestShort struct {
	ID       string `json:"pull_request_id"`
	Name     string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
	Status   string `json:"status"`
}

type PRMergeRequest struct {
	PullRequestID string `json:"pull_request_id"`
}

type PullRequestRepository interface {
	CreatePR(ctx context.Context, pr PullRequest) error
	GetPR(ctx context.Context, prID string) (*PullRequest, error)
	UpdatePR(ctx context.Context, pr PullRequest) error
	PRExists(ctx context.Context, prID string) (bool, error)
}

type PullRequestService interface {
	CreatePR(ctx context.Context, prReq PRCreateRequest) (*PullRequest, error)
	MergePR(ctx context.Context, prID string) (*PullRequest, error)
	ReassignReviewer(ctx context.Context, prID, oldUserID string) (*PullRequest, string, error)
}
