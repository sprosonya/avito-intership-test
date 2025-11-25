package pull_request

import (
	"encoding/json"
	"net/http"
	"review/internal/models"
	"review/pkg/errorHTTP"
)

func (prr *PRRouter) CreatePR(w http.ResponseWriter, r *http.Request) {
	log := prr.log.With("handler", "CreatePR")

	var request models.PRCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		errorHTTP.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID, "pr_name", request.PullRequestName, "author", request.AuthorID)
	log.Info("processing PR creation request")

	pr, err := prr.PullRequestUC.CreatePR(r.Context(), request)
	if err != nil {
		switch err {
		case models.ErrPRExists:
			log.Warn("PR already exists")
			errorHTTP.WriteError(w, http.StatusConflict, models.ErrPRExists.Error())
		case models.ErrNotFound:
			log.Warn("author not found")
			errorHTTP.WriteError(w, http.StatusNotFound, "author/team not found")
		case models.ErrNoCandidate:
			log.Warn("no candidate for reviewers")
			errorHTTP.WriteError(w, http.StatusNotFound, "no candidate for reviewers")
		default:
			log.Error("failed to create PR", "error", err)
			errorHTTP.WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Info("PR created successfully")
}
