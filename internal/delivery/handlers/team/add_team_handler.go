package team

import (
	"encoding/json"
	"net/http"
	"review/internal/models"
	"review/pkg/errorHTTP"
)

func (tr *TeamRouter) AddTeam(w http.ResponseWriter, r *http.Request) {
	log := tr.log.With("handler", "AddTeam")

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		log.Warn("invalid request body", "error", err)
		errorHTTP.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("team", team.Name, "members_count", len(team.Members))
	log.Info("processing team creation request")

	createdTeam, err := tr.teamUC.CreateTeam(r.Context(), team)
	if err != nil {
		switch err {
		case models.ErrTeamExists:
			log.Warn("team already exists")
			errorHTTP.WriteError(w, http.StatusBadRequest, models.ErrTeamExists.Error())
		default:
			log.Error("failed to create team", "error", err)
			errorHTTP.WriteError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"team": createdTeam,
	}); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Info("team created successfully")
}
