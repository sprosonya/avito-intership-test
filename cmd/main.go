package main

import (
	"review/config"
	"review/internal/app"
	"review/pkg/logger"

	_ "github.com/lib/pq"
)

func main() {
	log := logger.New("development")
	log.Info("starting PR service")

	cfg := config.Load()

	err := app.Run(cfg, log)
	if err != nil {
		panic(err)
	}
}
