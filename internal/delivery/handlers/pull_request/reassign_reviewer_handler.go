package pull_request

import (
	"encoding/json"
	"net/http"
	"review/internal/models"
	"review/pkg/errorHTTP"
)

func (prr *PRRouter) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	log := prr.log.With("handler", "ReassignReviewer")

	var request struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		errorHTTP.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID, "old_reviewer", request.OldUserID)
	log.Info("processing reviewer reassignment request")

	pr, newReviewer, err := prr.PullRequestUC.ReassignReviewer(r.Context(), request.PullRequestID, request.OldUserID)
	if err != nil {
		switch err {
		case models.ErrPRMerged:
			log.Warn("cannot reassign on merged PR")
			errorHTTP.WriteError(w, http.StatusConflict, models.ErrPRMerged.Error())
		case models.ErrNotAssigned:
			log.Warn("reviewer not assigned to PR")
			errorHTTP.WriteError(w, http.StatusConflict, models.ErrNotAssigned.Error())
		case models.ErrNoCandidate:
			log.Warn("no replacement candidate found")
			errorHTTP.WriteError(w, http.StatusConflict, models.ErrNoCandidate.Error())
		case models.ErrNotFound:
			log.Warn("PR or user not found")
			errorHTTP.WriteError(w, http.StatusNotFound, "PR or user not found")
		default:
			log.Error("failed to reassign reviewer", "error", err)
			errorHTTP.WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewer,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Info("reviewer reassigned successfully", "new_reviewer", newReviewer)
}
