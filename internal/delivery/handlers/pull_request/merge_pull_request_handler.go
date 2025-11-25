package pull_request

import (
	"encoding/json"
	"net/http"
	"review/internal/models"
	"review/pkg/errorHTTP"
)

func (prr *PRRouter) MergePR(w http.ResponseWriter, r *http.Request) {
	log := prr.log.With("handler", "MergePR")

	var request models.PRMergeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		errorHTTP.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID)
	log.Info("processing PR merge request")

	pr, err := prr.PullRequestUC.MergePR(r.Context(), request.PullRequestID)
	if err != nil {
		log.Error("failed to merge PR", "error", err)
		errorHTTP.WriteError(w, http.StatusNotFound, "PR not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"pr": pr,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Info("PR merged successfully")
}
