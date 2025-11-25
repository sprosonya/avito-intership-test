package usecase

import (
	"context"
	"log/slog"
	"review/internal/models"
)

type UserUseCase struct {
	userRepo models.UserRepository
	log      *slog.Logger
}

func NewUserUseCase(userRepo models.UserRepository, log *slog.Logger) models.UserService {
	return &UserUseCase{
		userRepo: userRepo,
		log:      log,
	}
}

func (uc *UserUseCase) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	log := uc.log.With("user_id", userID, "is_active", isActive)
	log.Info("setting user active status")

	exists, err := uc.userRepo.UserExists(ctx, userID)
	if err != nil {
		log.Error("failed to check user existence", "error", err)
		return nil, err
	}
	if !exists {
		log.Warn("user does not exist")
		return nil, models.ErrNotFound
	}

	user, err := uc.userRepo.SetUserActive(ctx, userID, isActive)
	if err != nil {
		log.Error("failed to set user active status", "error", err)
		return nil, err
	}

	log.Info("user active status updated")
	return user, nil
}

func (uc *UserUseCase) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error) {
	log := uc.log.With("reviewer", reviewerID)
	log.Debug("getting PRs by reviewer")

	exists, err := uc.userRepo.UserExists(ctx, reviewerID)
	if err != nil {
		log.Error("failed to check user existence", "error", err)
		return nil, err
	}
	if !exists {
		log.Warn("user does not exist")
		return nil, models.ErrNotFound
	}

	prs, err := uc.userRepo.GetPRsByReviewer(ctx, reviewerID)
	if err != nil {
		log.Error("failed to get PRs by reviewer", "error", err)
		return nil, err
	}

	log.Debug("retrieved PRs for reviewer", "prs_count", len(prs))
	return prs, nil
}
