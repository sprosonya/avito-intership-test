package user

import (
	"github.com/gorilla/mux"
	"log/slog"
	"review/internal/models"
)

type UserRouter struct {
	userUC models.UserService
	log    *slog.Logger
}

func NewUserRouter(ts models.UserService, log *slog.Logger) *UserRouter {
	return &UserRouter{userUC: ts, log: log}
}

func (ur *UserRouter) ConfigureUserRouter(mux *mux.Router) {
	mux.HandleFunc("/users/setIsActive", ur.SetUserActive).Methods("POST")
	mux.HandleFunc("/users/getReview", ur.GetPRsByReviewer).Methods("GET")
}
