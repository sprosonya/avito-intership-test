package handlers

import (
	"github.com/gorilla/mux"
)

func NewRouter(teamHandler *TeamHandler, userHandler *UserHandler, prHandler *PRHandler) *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/team/add", teamHandler.AddTeam).Methods("POST")
	router.HandleFunc("/team/get", teamHandler.GetTeam).Methods("GET")
	router.HandleFunc("/users/setIsActive", userHandler.SetUserActive).Methods("POST")
	router.HandleFunc("/pullRequest/create", prHandler.CreatePR).Methods("POST")
	router.HandleFunc("/pullRequest/merge", prHandler.MergePR).Methods("POST")
	router.HandleFunc("/pullRequest/reassign", prHandler.ReassignReviewer).Methods("POST")
	router.HandleFunc("/users/getReview", prHandler.GetPRsByReviewer).Methods("GET")

	return router
}
