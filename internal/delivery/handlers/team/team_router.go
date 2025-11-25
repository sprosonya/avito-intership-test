package team

import (
	"github.com/gorilla/mux"
	"log/slog"
	"review/internal/models"
)

type TeamRouter struct {
	teamUC models.TeamService
	log    *slog.Logger
}

func NewTeamRouter(ts models.TeamService, log *slog.Logger) *TeamRouter {
	return &TeamRouter{teamUC: ts, log: log}
}

func (ts *TeamRouter) ConfigureTeamRouter(mux *mux.Router) {
	mux.HandleFunc("/team/add", ts.AddTeam).Methods("POST")
	mux.HandleFunc("/team/get", ts.GetTeam).Methods("GET")
}
