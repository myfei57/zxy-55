package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleQuotaList(w http.ResponseWriter, _ *http.Request) {
	views := make([]quotaView, 0, len(d.Quota.All()))
	for _, q := range d.Quota.All() {
		views = append(views, toQuotaView(q))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleQuotaGet(w http.ResponseWriter, r *http.Request) {
	q, err := d.Quota.Snapshot(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toQuotaView(q))
}

func (d Dependencies) handleQuotaLedgerTotal(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]int{
		"total": d.Quota.LedgerTotal(chi.URLParam(r, "id")),
	})
}

func (d Dependencies) handleQuotaConsume(w http.ResponseWriter, r *http.Request) {
	var req quotaRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Quota.Consume(chi.URLParam(r, "id"), req.Amount, req.Reason); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"consumed": req.Amount})
}

func (d Dependencies) handleQuotaRelease(w http.ResponseWriter, r *http.Request) {
	var req quotaRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Quota.Release(chi.URLParam(r, "id"), req.Amount, req.Reason); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"released": req.Amount})
}

func (d Dependencies) handleQuotaReset(w http.ResponseWriter, r *http.Request) {
	if err := d.Quota.Reset(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"reset": chi.URLParam(r, "id")})
}
