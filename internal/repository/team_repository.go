package repository

import (
	"context"
	"database/sql"
	"log/slog"
	"review/internal/models"
)

type TeamRepository struct {
	db  *sql.DB
	log *slog.Logger
}

func NewTeamRepository(db *sql.DB, log *slog.Logger) models.TeamRepository {
	return &TeamRepository{
		db:  db,
		log: log,
	}
}

func (r *TeamRepository) CreateTeam(ctx context.Context, team models.Team) error {
	log := r.log.With("operation", "CreateTeam", "team", team.Name)
	log.Debug("starting transaction")

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("failed to begin transaction", "error", err)
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		"INSERT INTO teams (name) VALUES ($1)",
		team.Name)
	if err != nil {
		log.Error("failed to insert team", "error", err)
		return err
	}

	for _, member := range team.Members {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO users (id, username, is_active, team_name) 
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE SET 
			 username = EXCLUDED.username, 
			 is_active = EXCLUDED.is_active, 
			 team_name = EXCLUDED.team_name`,
			member.ID, member.Username, member.IsActive, team.Name)
		if err != nil {
			log.Error("failed to insert/update user", "user", member.ID, "error", err)
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		log.Error("failed to commit transaction", "error", err)
		return err
	}

	log.Debug("team created successfully")
	return nil
}

func (r *TeamRepository) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	log := r.log.With("operation", "GetTeam", "team", teamName)
	log.Debug("querying team")

	rows, err := r.db.QueryContext(ctx,
		`SELECT u.id, u.username, u.is_active 
		 FROM users u 
		 WHERE u.team_name = $1`, teamName)
	if err != nil {
		log.Error("failed to query team members", "error", err)
		return nil, err
	}
	defer rows.Close()

	var members []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.IsActive); err != nil {
			log.Error("failed to scan user", "error", err)
			return nil, err
		}
		members = append(members, user)
	}

	if len(members) == 0 {
		log.Debug("no members found for team")
		return nil, models.ErrNotFound
	}

	log.Debug("team retrieved successfully", "members_count", len(members))
	return &models.Team{
		Name:    teamName,
		Members: members,
	}, nil
}

func (r *TeamRepository) TeamExists(ctx context.Context, teamName string) (bool, error) {
	log := r.log.With("operation", "TeamExists", "team", teamName)
	log.Debug("checking team existence")

	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)", teamName).Scan(&exists)
	if err != nil {
		log.Error("failed to check team existence", "error", err)
		return false, err
	}

	log.Debug("team existence checked", "exists", exists)
	return exists, err
}
