package app

import (
	"log/slog"
	"review/config"
	"review/internal/delivery"
	"review/services/postgres"
)

func Run(cfg *config.Config, log *slog.Logger) error {
	dbPostgres, err := postgres.InitPostgres(cfg, log)
	if err != nil {
		return err
	}

	server := delivery.NewServer(cfg)
	server.ConfigureRouters(dbPostgres, log)

	if err := server.Start(log); err != nil {
		return err
	}
	return nil
}
