package httpapi

import (
	"net/http"

	"environment-sample-platform/internal/repository"
)

func (a *API) openDisposition(w http.ResponseWriter, r *http.Request) {
	var in repository.DispositionInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenDisposition(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closeDisposition(w http.ResponseWriter, r *http.Request) {
	if err := a.service.CloseDisposition(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startDisposition(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkDispositionInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
