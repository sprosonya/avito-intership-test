package pull_request

import (
	"github.com/gorilla/mux"
	"log/slog"
	"review/internal/models"
)

type PRRouter struct {
	PullRequestUC models.PullRequestService
	log           *slog.Logger
}

func NewPRRouter(pr models.PullRequestService, log *slog.Logger) *PRRouter {
	return &PRRouter{PullRequestUC: pr, log: log}
}

func (pr *PRRouter) ConfigurePRRouter(mux *mux.Router) {
	mux.HandleFunc("/pullRequest/create", pr.CreatePR).Methods("POST")
	mux.HandleFunc("/pullRequest/merge", pr.MergePR).Methods("POST")
	mux.HandleFunc("/pullRequest/reassign", pr.ReassignReviewer).Methods("POST")
}
