package httpapi

import (
	"net/http"

	"environment-sample-platform/internal/domain"
)

func (a *API) listOperators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListOperators(r.Context(), domain.OperatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameOperatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameOperator(w http.ResponseWriter, r *http.Request) {
	var in renameOperatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameOperator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
