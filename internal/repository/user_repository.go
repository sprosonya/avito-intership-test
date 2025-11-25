package repository

import (
	"context"
	"database/sql"
	"log/slog"
	"review/internal/models"
)

type UserRepository struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUserRepository(db *sql.DB, log *slog.Logger) models.UserRepository {
	return &UserRepository{
		db:  db,
		log: log,
	}
}

func (r *UserRepository) UserExists(ctx context.Context, userID string) (bool, error) {
	log := r.log.With("operation", "UserExists", "user", userID)
	log.Debug("checking user existence")

	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)", userID).Scan(&exists)
	if err != nil {
		log.Error("failed to check user existence", "error", err)
		return false, err
	}

	log.Debug("user existence checked", "exists", exists)
	return exists, err
}

func (r *UserRepository) GetUser(ctx context.Context, userID string) (*models.User, error) {
	log := r.log.With("operation", "GetUser", "user", userID)
	log.Debug("querying user")

	var user models.User
	err := r.db.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.is_active, u.team_name FROM users u WHERE u.id = $1`,
		userID).Scan(&user.ID, &user.Username, &user.IsActive, &user.TeamName)

	if err == sql.ErrNoRows {
		log.Debug("user not found")
		return nil, models.ErrNotFound
	}
	if err != nil {
		log.Error("failed to query user", "error", err)
		return nil, err
	}

	log.Debug("user retrieved successfully", "team", user.TeamName)
	return &user, nil
}

func (r *UserRepository) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	log := r.log.With("operation", "SetUserActive", "user", userID, "is_active", isActive)
	log.Debug("updating user active status")

	var user models.User

	err := r.db.QueryRowContext(ctx,
		`UPDATE users SET is_active = $1 
		 WHERE id = $2 
		 RETURNING id, username, is_active, team_name`,
		isActive, userID).Scan(&user.ID, &user.Username, &user.IsActive, &user.TeamName)

	if err == sql.ErrNoRows {
		log.Debug("user not found for update")
		return nil, models.ErrNotFound
	}
	if err != nil {
		log.Error("failed to update user active status", "error", err)
		return nil, err
	}

	log.Debug("user active status updated successfully")
	return &user, nil
}

func (r *UserRepository) GetActiveTeamMembers(ctx context.Context, teamName string, excludeUserID string) ([]models.User, error) {
	log := r.log.With("operation", "GetActiveTeamMembers", "team", teamName, "exclude_user", excludeUserID)
	log.Debug("querying active team members")

	rows, err := r.db.QueryContext(ctx,
		`SELECT u.id, u.username
		 FROM users u 
		 WHERE u.team_name = $1 AND u.is_active = true AND u.id != $2`,
		teamName, excludeUserID)
	if err != nil {
		log.Error("failed to query active team members", "error", err)
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username); err != nil {
			log.Error("failed to scan user", "error", err)
			return nil, err
		}

		users = append(users, user)
	}

	log.Debug("active team members retrieved", "count", len(users))
	return users, nil
}

func (r *UserRepository) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]models.PullRequestShort, error) {
	log := r.log.With("operation", "GetPRsByReviewer", "reviewer", reviewerID)
	log.Debug("querying PRs by reviewer")

	rows, err := r.db.QueryContext(ctx,
		`SELECT p.id, p.name, p.author_id, p.is_merged
		 FROM pull_requests p
		 JOIN pull_request_reviewers prr ON p.id = prr.pr_id
		 WHERE prr.user_id = $1`, reviewerID)
	if err != nil {
		log.Error("failed to query PRs by reviewer", "error", err)
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequestShort
	for rows.Next() {
		var pr models.PullRequestShort
		var isMerged bool
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &isMerged); err != nil {
			log.Error("failed to scan PR", "error", err)
			return nil, err
		}
		pr.Status = "OPEN"
		if isMerged {
			pr.Status = "MERGED"
		}
		prs = append(prs, pr)
	}

	log.Debug("PRs by reviewer retrieved", "count", len(prs))
	return prs, nil
}
