package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleSafetyStatus(w http.ResponseWriter, _ *http.Request) {
	zoneStates := map[string]bool{}
	for _, z := range d.Zones.All() {
		zoneStates[z.ID] = d.Safety.ZoneClear(z.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"e_stop":       d.Safety.IsEStop(),
		"stage_clear":  d.Stage.Clear,
		"zones":        d.Zones.All(),
		"zone_states":  zoneStates,
		"lockout_list": d.Safety.Lockouts(),
	})
}

func (d Dependencies) handleEStopSet(w http.ResponseWriter, r *http.Request) {
	var req eStopRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Safety.SetEStop(req.On); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"e_stop": req.On})
}

func (d Dependencies) handleEStopRelease(w http.ResponseWriter, _ *http.Request) {
	if err := d.Safety.ReleaseEStop(); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"e_stop": false})
}

func (d Dependencies) handleStageClear(w http.ResponseWriter, _ *http.Request) {
	if err := d.Safety.ConfirmStageClear(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stage_clear": true})
}

func (d Dependencies) handleZoneConfirm(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "zoneID")
	if err := d.Safety.ConfirmZone(zoneID); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"confirmed": zoneID})
}

func (d Dependencies) handleInterlockRelease(w http.ResponseWriter, r *http.Request) {
	var req interlockRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Safety.InterlockRelease(req.LiftID, req.ZoneID); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"released": req.LiftID})
}

func (d Dependencies) handleMaintenanceRelease(w http.ResponseWriter, r *http.Request) {
	var req maintenanceReleaseRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Safety.ReleaseMaintenance(req.LiftID, req.Reason); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"released": req.LiftID})
}

func (d Dependencies) handleOverloadReset(w http.ResponseWriter, r *http.Request) {
	var req overloadResetRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Safety.ResetOverload(req.HoistID, req.Source); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"reset": req.HoistID})
}
