package httpapi

import (
	"net/http"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
)

type assignmentRequest struct {
	PlanID     string    `json:"plan_id"`
	SiteID     string    `json:"site_id"`
	OperatorID string    `json:"operator_id"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}

func (a *API) createAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentRequest
	if !decode(w, r, &in) {
		return
	}
	operator, err := a.service.LoadOperator(r.Context(), in.OperatorID)
	if err != nil {
		writeError(w, err)
		return
	}
	assignment := repository.NewAssignment(in.PlanID, in.SiteID, in.OperatorID, in.StartsAt, in.EndsAt)
	if err := a.service.AssignSite(r.Context(), meta(r), assignment, operator); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

type assignmentAdvanceRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (a *API) advanceAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentAdvanceRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "completed" && in.Status != "cancelled" {
		writeError(w, domain.ErrConflict)
		return
	}
	if err := a.service.AdvanceAssignment(r.Context(), meta(r), r.PathValue("id"), in.Status, in.Version); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Status})
}
