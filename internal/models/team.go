package models

import "context"

type Team struct {
	Name    string `json:"team_name"`
	Members []User `json:"members"`
}

type TeamRepository interface {
	CreateTeam(ctx context.Context, team Team) error
	GetTeam(ctx context.Context, teamName string) (*Team, error)
	TeamExists(ctx context.Context, teamName string) (bool, error)
}

type TeamService interface {
	CreateTeam(ctx context.Context, team Team) (*Team, error)
	GetTeam(ctx context.Context, teamName string) (*Team, error)
}
