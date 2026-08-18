package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"environment-sample-platform/internal/domain"
	"environment-sample-platform/internal/repository"
	"environment-sample-platform/internal/service"
	"github.com/google/uuid"
)

type API struct {
	service *service.Service
	ready   func(context.Context) error
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/plans", a.createPlan)
	mux.HandleFunc("POST /v1/plans/{id}/schedule", a.schedulePlan)
	mux.HandleFunc("POST /v1/plans/{id}/collecting", a.startCollection)
	mux.HandleFunc("POST /v1/plans/{id}/close", a.closePlan)
	mux.HandleFunc("GET /v1/plans/{id}/progress", a.planProgress)
	mux.HandleFunc("GET /v1/plans", a.listPlans)
	mux.HandleFunc("GET /v1/plans/{id}/sites", a.listPlanSites)
	mux.HandleFunc("GET /v1/plans/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/operators", a.createOperator)
	mux.HandleFunc("GET /v1/operators", a.listOperators)
	mux.HandleFunc("POST /v1/operators/{id}/rename", a.renameOperator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/samples", a.createSample)
	mux.HandleFunc("POST /v1/samples/{id}/collect", a.collectSample)
	mux.HandleFunc("POST /v1/samples/{id}/handoff", a.handoffSample)
	mux.HandleFunc("POST /v1/samples/{id}/receive", a.receiveSample)
	mux.HandleFunc("POST /v1/samples/{id}/dispose", a.disposeSample)
	mux.HandleFunc("GET /v1/samples", a.listSamples)
	mux.HandleFunc("POST /v1/batches", a.createBatch)
	mux.HandleFunc("POST /v1/batches/{id}/start", a.startBatch)
	mux.HandleFunc("POST /v1/batches/{id}/complete", a.completeBatch)
	mux.HandleFunc("POST /v1/batches/{id}/cancel", a.cancelBatch)
	mux.HandleFunc("POST /v1/results", a.submitResult)
	mux.HandleFunc("POST /v1/results/{id}/review", a.reviewResult)
	mux.HandleFunc("POST /v1/dispositions", a.openDisposition)
	mux.HandleFunc("POST /v1/dispositions/{id}/start", a.startDisposition)
	mux.HandleFunc("POST /v1/dispositions/{id}/close", a.closeDisposition)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type planRequest struct {
	Code      string                 `json:"code"`
	Name      string                 `json:"name"`
	Timezone  string                 `json:"timezone"`
	StartsAt  time.Time              `json:"starts_at"`
	EndsAt    time.Time              `json:"ends_at"`
	CreatedBy string                 `json:"created_by"`
	Sites     []repository.SiteInput `json:"sites"`
}

func (a *API) createPlan(w http.ResponseWriter, r *http.Request) {
	var in planRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreatePlan(r.Context(), meta(r), service.CreatePlanRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, Sites: in.Sites})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) schedulePlan(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanScheduled)
}
func (a *API) startCollection(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanCollecting)
}
func (a *API) closePlan(w http.ResponseWriter, r *http.Request) {
	a.advancePlan(w, r, domain.PlanClosed)
}

func (a *API) advancePlan(w http.ResponseWriter, r *http.Request, next domain.PlanStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.PlanScheduled:
		err = a.service.SchedulePlan(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PlanCollecting:
		err = a.service.StartCollection(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.PlanClosed:
		err = a.service.ClosePlan(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createSample(w http.ResponseWriter, r *http.Request) {
	var in repository.SampleInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateSample(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) collectSample(w http.ResponseWriter, r *http.Request) {
	a.moveSample(w, r, domain.SampleCollected)
}

func (a *API) disposeSample(w http.ResponseWriter, r *http.Request) {
	a.moveSample(w, r, domain.SampleDisposed)
}

func (a *API) moveSample(w http.ResponseWriter, r *http.Request, next domain.SampleStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.SampleCollected {
		err = a.service.CollectSample(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.DisposeSample(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) handoffSample(w http.ResponseWriter, r *http.Request) {
	a.custody(w, r, domain.SampleTransit)
}

func (a *API) receiveSample(w http.ResponseWriter, r *http.Request) {
	a.custody(w, r, domain.SampleReceived)
}

type custodyRequest struct {
	From       *string   `json:"from_operator"`
	To         string    `json:"to_operator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) custody(w http.ResponseWriter, r *http.Request, next domain.SampleStatus) {
	var in custodyRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.CustodyInput{SampleID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.SampleTransit {
		err = a.service.HandoffChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.ReceiveChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listSamples(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListSamples(r.Context(), offset, limit, r.URL.Query().Get("plan_id"), domain.SampleStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type batchRequest struct {
	repository.BatchInput
	SampleIDs []string `json:"sample_ids"`
}

func (a *API) createBatch(w http.ResponseWriter, r *http.Request) {
	var in batchRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateBatch(r.Context(), meta(r), in.BatchInput, append([]string(nil), in.SampleIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitResult(w http.ResponseWriter, r *http.Request) {
	var in repository.ResultInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitResult(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	SampleID      string `json:"sample_id"`
	Accepted      bool   `json:"accepted"`
	ResultVersion int64  `json:"result_version"`
	SampleVersion int64  `json:"sample_version"`
}

func (a *API) reviewResult(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewResult(r.Context(), meta(r), r.PathValue("id"), in.SampleID, in.Accepted, in.ResultVersion, in.SampleVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	operator := strings.TrimSpace(r.Header.Get("X-Operator-ID"))
	var operatorID *string
	if _, err := uuid.Parse(operator); err == nil {
		operatorID = &operator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), OperatorID: operatorID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
