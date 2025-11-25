package user

import (
	"encoding/json"
	"net/http"
	"review/pkg/errorHTTP"
)

func (prr *UserRouter) GetPRsByReviewer(w http.ResponseWriter, r *http.Request) {
	log := prr.log.With("handler", "GetPRsByReviewer")

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		log.Warn("user_id parameter is required")
		errorHTTP.WriteError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	log = log.With("user_id", userID)
	log.Info("processing get PRs by reviewer request")

	prs, err := prr.userUC.GetPRsByReviewer(r.Context(), userID)
	if err != nil {
		log.Error("failed to get PRs by reviewer", "error", err)
		errorHTTP.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prs,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Debug("PRs retrieved successfully", "prs_count", len(prs))
}
