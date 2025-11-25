package team

import (
	"encoding/json"
	"net/http"
	"review/pkg/errorHTTP"
)

func (tr *TeamRouter) GetTeam(w http.ResponseWriter, r *http.Request) {
	log := tr.log.With("handler", "GetTeam")

	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		log.Warn("team_name parameter is required")
		errorHTTP.WriteError(w, http.StatusBadRequest, "team_name is required")
		return
	}

	log = log.With("team", teamName)
	log.Info("processing get team request")

	team, err := tr.teamUC.GetTeam(r.Context(), teamName)
	if err != nil {
		log.Warn("team not found", "error", err)
		errorHTTP.WriteError(w, http.StatusNotFound, "team not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(team); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Debug("team retrieved successfully", "members_count", len(team.Members))
}
