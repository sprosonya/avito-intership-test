package user

import (
	"encoding/json"
	"net/http"
	"review/internal/models"
	"review/pkg/errorHTTP"
)

func (ur *UserRouter) SetUserActive(w http.ResponseWriter, r *http.Request) {
	log := ur.log.With("handler", "SetUserActive")

	var request models.UserActivityChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		errorHTTP.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("user_id", request.ID, "is_active", request.IsActive)
	log.Info("processing set user active request")

	user, err := ur.userUC.SetUserActive(r.Context(), request.ID, request.IsActive)
	if err != nil {
		log.Error("failed to set user active", "error", err)
		errorHTTP.WriteError(w, http.StatusNotFound, "user not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Info("user active status updated successfully")
}
