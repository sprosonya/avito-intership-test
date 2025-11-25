package usecase

import (
	"context"
	"errors"
	"log/slog"
	"math/rand"
	"review/internal/models"
	"slices"
	"time"
)

type PRUseCase struct {
	prRepo   models.PullRequestRepository
	userRepo models.UserRepository
	log      *slog.Logger
}

func NewPRUseCase(prRepo models.PullRequestRepository, userRepo models.UserRepository, log *slog.Logger) models.PullRequestService {
	return &PRUseCase{
		prRepo:   prRepo,
		userRepo: userRepo,
		log:      log,
	}
}

func (uc *PRUseCase) CreatePR(ctx context.Context, prReq models.PRCreateRequest) (*models.PullRequest, error) {
	log := uc.log.With("pr_id", prReq.PullRequestID, "pr_name", prReq.PullRequestName, "author", prReq.AuthorID)
	log.Info("creating pull request")

	exists, err := uc.prRepo.PRExists(ctx, prReq.PullRequestID)
	if err != nil {
		log.Error("failed to check PR existence", "error", err)
		return nil, err
	}
	if exists {
		log.Warn("PR already exists")
		return nil, models.ErrPRExists
	}

	exists, err = uc.userRepo.UserExists(ctx, prReq.AuthorID)
	if err != nil {
		log.Error("failed to check user existence", "error", err)
		return nil, models.ErrNotFound
	}

	author, err := uc.userRepo.GetUser(ctx, prReq.AuthorID)
	if err != nil {
		log.Error("failed to get author", "error", err)
		return nil, err
	}
	if author.TeamName == "" {
		log.Error("user is not in team")
		return nil, models.ErrNotFound
	}

	reviewers, err := uc.assignReviewers(ctx, author.TeamName, prReq.AuthorID)
	if err != nil {
		if errors.Is(err, models.ErrNoCandidate) {
			return nil, models.ErrNoCandidate
		} else {
			log.Error("failed to assign reviewers", "error", err)
			return nil, err
		}
	}

	now := time.Now()
	pr := models.PullRequest{
		ID:                prReq.PullRequestID,
		Name:              prReq.PullRequestName,
		AuthorID:          prReq.AuthorID,
		Status:            "OPEN",
		AssignedReviewers: reviewers,
		CreatedAt:         &now,
	}

	if err := uc.prRepo.CreatePR(ctx, pr); err != nil {
		log.Error("failed to create PR in repository", "error", err)
		return nil, err
	}

	log.Info("PR created successfully", "reviewers", reviewers, "reviewers_count", len(reviewers))
	return &pr, nil
}

func (uc *PRUseCase) MergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	log := uc.log.With("pr_id", prID)
	log.Info("merging pull request")

	pr, err := uc.prRepo.GetPR(ctx, prID)
	if err != nil {
		log.Error("failed to get PR for merge", "error", err)
		return nil, err
	}

	if pr.Status == "MERGED" {
		log.Info("PR already merged")
		return pr, nil
	}

	now := time.Now()
	pr.Status = "MERGED"
	pr.MergedAt = &now

	if err := uc.prRepo.UpdatePR(ctx, *pr); err != nil {
		log.Error("failed to merge PR in repository", "error", err)
		return nil, err
	}

	log.Info("PR merged successfully")
	return pr, nil
}

func (uc *PRUseCase) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*models.PullRequest, string, error) {
	log := uc.log.With("pr_id", prID, "old_reviewer", oldUserID)
	log.Info("reassigning reviewer")

	pr, err := uc.prRepo.GetPR(ctx, prID)
	if err != nil {
		log.Error("failed to get PR for reassignment", "error", err)
		return nil, "", err
	}

	if pr.Status == "MERGED" {
		log.Warn("cannot reassign on merged PR")
		return nil, "", models.ErrPRMerged
	}

	if !slices.Contains(pr.AssignedReviewers, oldUserID) {
		log.Warn("reviewer not assigned to PR")
		return nil, "", models.ErrNotAssigned
	}

	oldReviewer, err := uc.userRepo.GetUser(ctx, oldUserID)
	if err != nil {
		log.Error("failed to get old reviewer", "error", err)
		return nil, "", err
	}

	newReviewerID, err := uc.findReplacement(ctx, oldReviewer.TeamName, pr.AssignedReviewers, oldUserID, pr.AuthorID)
	if err != nil {
		log.Error("failed to find replacement reviewer", "team", oldReviewer.TeamName, "error", err)
		return nil, "", err
	}

	for i, reviewer := range pr.AssignedReviewers {
		if reviewer == oldUserID {
			pr.AssignedReviewers[i] = newReviewerID
			break
		}
	}

	if err := uc.prRepo.UpdatePR(ctx, *pr); err != nil {
		log.Error("failed to update PR after reassignment", "error", err)
		return nil, "", err
	}

	log.Info("reviewer reassigned successfully", "new_reviewer", newReviewerID)
	return pr, newReviewerID, nil
}

func (uc *PRUseCase) assignReviewers(ctx context.Context, teamName, excludeUserID string) ([]string, error) {
	log := uc.log.With("team", teamName, "exclude_user", excludeUserID)

	availableReviewers, err := uc.userRepo.GetActiveTeamMembers(ctx, teamName, excludeUserID)
	if err != nil {
		return nil, err
	}

	if len(availableReviewers) == 0 {
		log.Warn("no available reviewers found")
		return []string{}, models.ErrNoCandidate
	}

	rand.New(rand.NewSource(time.Now().UnixNano()))
	rand.Shuffle(len(availableReviewers), func(i, j int) {
		availableReviewers[i], availableReviewers[j] = availableReviewers[j], availableReviewers[i]
	})

	count := min(2, len(availableReviewers))
	reviewers := make([]string, count)
	for i := 0; i < count; i++ {
		reviewers[i] = availableReviewers[i].ID
	}

	log.Debug("assigned reviewers", "reviewers", reviewers, "available_count", len(availableReviewers))
	return reviewers, nil
}

func (uc *PRUseCase) findReplacement(ctx context.Context, teamName string, currentReviewers []string, oldUserID string, authorID string) (string, error) {
	log := uc.log.With("team", teamName, "old_reviewer", oldUserID)

	availableReviewers, err := uc.userRepo.GetActiveTeamMembers(ctx, teamName, oldUserID)
	if err != nil {
		return "", err
	}

	var candidates []models.User
	for _, reviewer := range availableReviewers {
		if !slices.Contains(currentReviewers, reviewer.ID) && reviewer.ID != authorID {
			candidates = append(candidates, reviewer)
		}
	}

	if len(candidates) == 0 {
		log.Warn("no replacement candidates found")
		return "", models.ErrNoCandidate
	}

	rand.New(rand.NewSource(time.Now().UnixNano()))
	selected := candidates[rand.Intn(len(candidates))].ID

	log.Debug("found replacement reviewer", "new_reviewer", selected, "candidates_count", len(candidates))
	return selected, nil
}
