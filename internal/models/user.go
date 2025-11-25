package models

import "context"

type User struct {
	ID       string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
	TeamName string `json:"team_name,omitempty"`
}

type UserActivityChangeRequest struct {
	ID       string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}

type UserRepository interface {
	GetUser(ctx context.Context, userID string) (*User, error)
	SetUserActive(ctx context.Context, userID string, isActive bool) (*User, error)
	GetActiveTeamMembers(ctx context.Context, teamName string, excludeUserID string) ([]User, error)
	UserExists(ctx context.Context, userID string) (bool, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) ([]PullRequestShort, error)
}

type UserService interface {
	SetUserActive(ctx context.Context, userID string, isActive bool) (*User, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) ([]PullRequestShort, error)
}
