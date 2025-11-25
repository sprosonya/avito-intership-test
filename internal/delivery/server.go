package delivery

import (
	"database/sql"
	"github.com/gorilla/mux"
	"log/slog"
	"net/http"
	"review/config"
	"review/internal/delivery/handlers/pull_request"
	"review/internal/delivery/handlers/team"
	"review/internal/delivery/handlers/user"
	"review/internal/repository"
	"review/internal/usecase"
	"time"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(cfg *config.Config) *Server {
	server := &Server{
		httpServer: &http.Server{
			Addr:         ":" + cfg.Server.Port,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
	}
	return server
}

func (s *Server) ConfigureRouters(db *sql.DB, log *slog.Logger) {
	teamRepo := repository.NewTeamRepository(db, log.With("component", "team_repo"))
	userRepo := repository.NewUserRepository(db, log.With("component", "user_repo"))
	prRepo := repository.NewPullRequestRepository(db, log.With("component", "pr_repo"))

	teamUC := usecase.NewTeamUseCase(teamRepo, userRepo, log.With("component", "team_usecase"))
	userUC := usecase.NewUserUseCase(userRepo, log.With("component", "user_usecase"))
	prUC := usecase.NewPRUseCase(prRepo, userRepo, log.With("component", "pr_usecase"))

	router := mux.NewRouter()
	router = router.PathPrefix("/").Subrouter()

	router.Use(LoggingMiddleware(log.With("component", "http")))
	userRouter := user.NewUserRouter(userUC, log.With("component", "user_router"))
	teamRouter := team.NewTeamRouter(teamUC, log.With("component", "team_router"))
	prRouter := pull_request.NewPRRouter(prUC, log.With("component", "pr_router"))

	userRouter.ConfigureUserRouter(router)
	teamRouter.ConfigureTeamRouter(router)
	prRouter.ConfigurePRRouter(router)

	s.httpServer.Handler = router
}

func (s *Server) Start(log *slog.Logger) error {
	log.Info("server starting", "port", s.httpServer.Addr)
	if err := s.httpServer.ListenAndServe(); err != nil {
		log.Error("server failed", "error", err)
		return err
	}
	return nil
}
