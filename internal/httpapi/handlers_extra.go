package httpapi

import (
	"net/http"
	"strconv"

	"environment-sample-platform/internal/domain"
)

type operatorRequest struct {
	Name string              `json:"name"`
	Role domain.OperatorRole `json:"role"`
}

func (a *API) createOperator(w http.ResponseWriter, r *http.Request) {
	var in operatorRequest
	if !decode(w, r, &in) {
		return
	}
	operator, err := a.service.RegisterOperator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, operator)
}

func (a *API) planProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.PlanProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) batchVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startBatch(w http.ResponseWriter, r *http.Request)    { a.changeBatch(w, r, "start") }
func (a *API) completeBatch(w http.ResponseWriter, r *http.Request) { a.changeBatch(w, r, "complete") }
func (a *API) cancelBatch(w http.ResponseWriter, r *http.Request)   { a.changeBatch(w, r, "cancel") }

func (a *API) changeBatch(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.batchVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartBatch(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteBatch(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelBatch(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
