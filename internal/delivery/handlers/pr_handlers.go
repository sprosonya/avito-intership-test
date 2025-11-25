package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"review/internal/models"
	"review/internal/usecase"
)

type PRHandler struct {
	prUC *usecase.PRUseCase
	log  *slog.Logger
}

func NewPRHandler(prUC *usecase.PRUseCase, log *slog.Logger) *PRHandler {
	return &PRHandler{
		prUC: prUC,
		log:  log,
	}
}

func (h *PRHandler) CreatePR(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "CreatePR")

	var request models.PRCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID, "pr_name", request.PullRequestName, "author", request.AuthorID)
	log.Info("processing PR creation request")

	pr, err := h.prUC.CreatePR(r.Context(), request)
	if err != nil {
		switch err {
		case models.ErrPRExists:
			log.Warn("PR already exists")
			writeError(w, http.StatusConflict, models.ErrPRExists.Error())
		case models.ErrNotFound:
			log.Warn("author not found")
			writeError(w, http.StatusNotFound, "author/team not found")
		case models.ErrNoCandidate:
			log.Warn("no candidate for reviewers")
			writeError(w, http.StatusNotFound, "no candidate for reviewers")
		default:
			log.Error("failed to create PR", "error", err)
			writeError(w, http.StatusInternalServerError, err.Error())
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

func (h *PRHandler) MergePR(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "MergePR")

	var request models.PRMergeRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID)
	log.Info("processing PR merge request")

	pr, err := h.prUC.MergePR(r.Context(), request.PullRequestID)
	if err != nil {
		log.Error("failed to merge PR", "error", err)
		writeError(w, http.StatusNotFound, "PR not found")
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

func (h *PRHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "ReassignReviewer")

	var request struct {
		PullRequestID string `json:"pull_request_id"`
		OldUserID     string `json:"old_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Warn("invalid request body", "error", err)
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	log = log.With("pr_id", request.PullRequestID, "old_reviewer", request.OldUserID)
	log.Info("processing reviewer reassignment request")

	pr, newReviewer, err := h.prUC.ReassignReviewer(r.Context(), request.PullRequestID, request.OldUserID)
	if err != nil {
		switch err {
		case models.ErrPRMerged:
			log.Warn("cannot reassign on merged PR")
			writeError(w, http.StatusConflict, models.ErrPRMerged.Error())
		case models.ErrNotAssigned:
			log.Warn("reviewer not assigned to PR")
			writeError(w, http.StatusConflict, models.ErrNotAssigned.Error())
		case models.ErrNoCandidate:
			log.Warn("no replacement candidate found")
			writeError(w, http.StatusConflict, models.ErrNoCandidate.Error())
		case models.ErrNotFound:
			log.Warn("PR or user not found")
			writeError(w, http.StatusNotFound, "PR or user not found")
		default:
			log.Error("failed to reassign reviewer", "error", err)
			writeError(w, http.StatusInternalServerError, err.Error())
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

func (h *PRHandler) GetPRsByReviewer(w http.ResponseWriter, r *http.Request) {
	log := h.log.With("handler", "GetPRsByReviewer")

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		log.Warn("user_id parameter is required")
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	log = log.With("user_id", userID)
	log.Info("processing get PRs by reviewer request")

	prs, err := h.prUC.GetPRsByReviewer(r.Context(), userID)
	if err != nil {
		log.Error("failed to get PRs by reviewer", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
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
