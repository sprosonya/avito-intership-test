package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"review/internal/models"
	"review/internal/usecase"
)

type TeamHandler struct {
	teamUC *usecase.TeamUseCase
	log    *slog.Logger
}

func NewTeamHandler(teamUC *usecase.TeamUseCase, log *slog.Logger) *TeamHandler {
	return &TeamHandler{
		teamUC: teamUC,
		log:    log,
	}
}

func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "AddTeam")

	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		log.Warn("invalid request body", "error", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("team", team.Name, "members_count", len(team.Members))
	log.Info("processing team creation request")

	createdTeam, err := h.teamUC.CreateTeam(r.Context(), team)
	if err != nil {
		switch err {
		case models.ErrTeamExists:
			log.Warn("team already exists")
			writeError(w, http.StatusBadRequest, models.ErrTeamExists.Error())
		default:
			log.Error("failed to create team", "error", err)
			writeError(w, http.StatusInternalServerError, err.Error())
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

func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "GetTeam")

	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		log.Warn("team_name parameter is required")
		writeError(w, http.StatusBadRequest, "team_name is required")
		return
	}

	log = log.With("team", teamName)
	log.Info("processing get team request")

	team, err := h.teamUC.GetTeam(r.Context(), teamName)
	if err != nil {
		log.Warn("team not found", "error", err)
		writeError(w, http.StatusNotFound, "team not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(team); err != nil {
		log.Error("failed to encode response", "error", err)
	}

	log.Debug("team retrieved successfully", "members_count", len(team.Members))
}
