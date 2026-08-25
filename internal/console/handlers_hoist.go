package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleHoistsList(w http.ResponseWriter, _ *http.Request) {
	views := make([]hoistView, 0, d.Hoists.Count())
	for _, h := range d.Hoists.All() {
		views = append(views, toHoistView(h))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleHoistGet(w http.ResponseWriter, r *http.Request) {
	h, err := d.Hoists.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toHoistView(h))
}

func (d Dependencies) handleHoistMove(w http.ResponseWriter, r *http.Request) {
	var req moveRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Steps < 0 || req.Steps > d.Limits.MaxHoistMoves {
		writeError(w, http.StatusBadRequest, errLimits("hoist move steps", d.Limits.MaxHoistMoves))
		return
	}
	if !d.Stage.ValidHeight(req.Target) {
		writeError(w, http.StatusBadRequest, errOutOfRange("hoist target", req.Target, d.Stage.Height))
		return
	}
	id := chi.URLParam(r, "id")
	h, err := d.Hoists.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	plan := h.PlanMove(req.Target, req.Steps)
	if _, err := h.Step(plan, req.Steps); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Hoists.Seek(id, req.Target); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, toHoistView(h))
}

func (d Dependencies) handleHoistOverload(w http.ResponseWriter, r *http.Request) {
	var req overloadRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	id := chi.URLParam(r, "id")
	if err := d.Hoists.TripOverload(id, req.Source); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"overloaded": id})
}

func (d Dependencies) handleHoistsRestore(w http.ResponseWriter, _ *http.Request) {
	if err := d.Hoists.Restore(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"restored": "hoists"})
}
