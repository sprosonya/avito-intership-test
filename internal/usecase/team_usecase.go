package usecase

import (
	"context"
	"log/slog"
	"review/internal/models"
)

type TeamUseCase struct {
	teamRepo models.TeamRepository
	userRepo models.UserRepository
	log      *slog.Logger
}

func NewTeamUseCase(teamRepo models.TeamRepository, userRepo models.UserRepository, log *slog.Logger) models.TeamService {
	return &TeamUseCase{
		teamRepo: teamRepo,
		userRepo: userRepo,
		log:      log,
	}
}

func (uc *TeamUseCase) CreateTeam(ctx context.Context, team models.Team) (*models.Team, error) {
	log := uc.log.With("team", team.Name, "members_count", len(team.Members))

	log.Info("creating team")

	exists, err := uc.teamRepo.TeamExists(ctx, team.Name)
	if err != nil {
		log.Error("failed to check team existence", "error", err)
		return nil, err
	}
	if exists {
		log.Warn("team already exists")
		return nil, models.ErrTeamExists
	}

	if err := uc.teamRepo.CreateTeam(ctx, team); err != nil {
		log.Error("failed to create team in repository", "error", err)
		return nil, err
	}

	log.Info("team created successfully")
	return &team, nil
}

func (uc *TeamUseCase) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	log := uc.log.With("team", teamName)
	log.Debug("getting team")

	exists, err := uc.teamRepo.TeamExists(ctx, teamName)
	if err != nil {
		log.Error("failed to check team existence", "error", err)
		return nil, err
	}
	if !exists {
		log.Warn("team does not exist")
		return nil, models.ErrNotFound
	}

	team, err := uc.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		log.Error("failed to get team", "error", err)
		return nil, err
	}

	log.Debug("team retrieved", "members_count", len(team.Members))
	return team, nil
}
