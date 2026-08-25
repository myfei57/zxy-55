package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleLiftsList(w http.ResponseWriter, _ *http.Request) {
	views := make([]liftView, 0, d.Lifts.Count())
	for _, l := range d.Lifts.All() {
		views = append(views, toLiftView(l))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleLiftGet(w http.ResponseWriter, r *http.Request) {
	l, err := d.Lifts.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toLiftView(l))
}

func (d Dependencies) handleLiftMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Lifts.MoveTo(chi.URLParam(r, "id"), req.Target); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"moved": chi.URLParam(r, "id")})
}

func (d Dependencies) handleLiftLockout(w http.ResponseWriter, r *http.Request) {
	var req lockoutRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Lifts.SetMaintenanceLockout(chi.URLParam(r, "id"), req.Reason); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"locked": chi.URLParam(r, "id")})
}

func (d Dependencies) handleLiftsRestore(w http.ResponseWriter, _ *http.Request) {
	if err := d.Lifts.Restore(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"restored": "lifts"})
}
