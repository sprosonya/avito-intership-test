package repository

import (
	"context"
	"database/sql"
	"log/slog"
	"review/internal/models"
)

type PullRequestRepository struct {
	db  *sql.DB
	log *slog.Logger
}

func NewPullRequestRepository(db *sql.DB, log *slog.Logger) *PullRequestRepository {
	return &PullRequestRepository{
		db:  db,
		log: log,
	}
}

func (r *PullRequestRepository) CreatePR(ctx context.Context, pr models.PullRequest) error {
	log := r.log.With("operation", "CreatePR", "pr_id", pr.ID)
	log.Debug("starting transaction for PR creation")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("failed to begin transaction", "error", err)
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO pull_requests (id, name, author_id, is_merged, created_at, merged_at) 
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		pr.ID, pr.Name, pr.AuthorID, pr.Status == "MERGED", pr.CreatedAt, pr.MergedAt)
	if err != nil {
		log.Error("failed to insert PR", "error", err)
		return err
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO pull_request_reviewers (pr_id, user_id) VALUES ($1, $2)",
			pr.ID, reviewerID)
		if err != nil {
			log.Error("failed to insert reviewer", "reviewer", reviewerID, "error", err)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("failed to commit transaction", "error", err)
		return err
	}

	log.Debug("PR created successfully", "reviewers_count", len(pr.AssignedReviewers))
	return nil
}

func (r *PullRequestRepository) GetPR(ctx context.Context, prID string) (*models.PullRequest, error) {
	log := r.log.With("operation", "GetPR", "pr_id", prID)
	log.Debug("querying PR")

	var pr models.PullRequest
	var isMerged bool
	var createdAt, mergedAt sql.NullTime

	err := r.db.QueryRowContext(ctx,
		`SELECT p.id, p.name, p.author_id, p.is_merged, p.created_at, p.merged_at
		 FROM pull_requests p 
		 WHERE p.id = $1`, prID).Scan(&pr.ID, &pr.Name, &pr.AuthorID, &isMerged, &createdAt, &mergedAt)

	if err == sql.ErrNoRows {
		log.Debug("PR not found")
		return nil, models.ErrNotFound
	}
	if err != nil {
		log.Error("failed to query PR", "error", err)
		return nil, err
	}

	pr.Status = "OPEN"
	if isMerged {
		pr.Status = "MERGED"
	}
	if createdAt.Valid {
		pr.CreatedAt = &createdAt.Time
	}
	if mergedAt.Valid {
		pr.MergedAt = &mergedAt.Time
	}

	rows, err := r.db.QueryContext(ctx,
		"SELECT user_id FROM pull_request_reviewers WHERE pr_id = $1", prID)
	if err != nil {
		log.Error("failed to query reviewers", "error", err)
		return nil, err
	}
	defer rows.Close()

	var reviewers []string
	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			log.Error("failed to scan reviewer", "error", err)
			return nil, err
		}
		reviewers = append(reviewers, reviewerID)
	}
	pr.AssignedReviewers = reviewers

	log.Debug("PR retrieved successfully", "status", pr.Status, "reviewers_count", len(reviewers))
	return &pr, nil
}

func (r *PullRequestRepository) UpdatePR(ctx context.Context, pr models.PullRequest) error {
	log := r.log.With("operation", "UpdatePR", "pr_id", pr.ID)
	log.Debug("starting transaction for PR update")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("failed to begin transaction", "error", err)
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`UPDATE pull_requests 
		 SET is_merged = $1, merged_at = $2 
		 WHERE id = $3`,
		pr.Status == "MERGED", pr.MergedAt, pr.ID)
	if err != nil {
		log.Error("failed to update PR", "error", err)
		return err
	}

	_, err = tx.ExecContext(ctx, "DELETE FROM pull_request_reviewers WHERE pr_id = $1", pr.ID)
	if err != nil {
		log.Error("failed to delete old reviewers", "error", err)
		return err
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err = tx.ExecContext(ctx,
			"INSERT INTO pull_request_reviewers (pr_id, user_id) VALUES ($1, $2)",
			pr.ID, reviewerID)
		if err != nil {
			log.Error("failed to insert reviewer", "reviewer", reviewerID, "error", err)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("failed to commit transaction", "error", err)
		return err
	}

	log.Debug("PR updated successfully", "reviewers_count", len(pr.AssignedReviewers))
	return nil
}

func (r *PullRequestRepository) PRExists(ctx context.Context, prID string) (bool, error) {
	log := r.log.With("operation", "PRExists", "pr_id", prID)
	log.Debug("checking PR existence")

	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM pull_requests WHERE id = $1)", prID).Scan(&exists)
	if err != nil {
		log.Error("failed to check PR existence", "error", err)
		return false, err
	}

	log.Debug("PR existence checked", "exists", exists)
	return exists, err
}
