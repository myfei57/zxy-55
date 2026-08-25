package console

import (
	"net/http"

	"stagectl/internal/cue"
	"stagectl/internal/light"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleLightsList(w http.ResponseWriter, _ *http.Request) {
	views := make([]lightView, 0, d.Lights.Count())
	for _, l := range d.Lights.All() {
		views = append(views, toLightView(l))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleLightGet(w http.ResponseWriter, r *http.Request) {
	l, err := d.Lights.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toLightView(l))
}

func (d Dependencies) handleLightOutput(w http.ResponseWriter, r *http.Request) {
	output, err := d.Lights.Output(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"output":  output,
		"percent": output.BrightnessPercent(),
	})
}

func (d Dependencies) handlePresetsList(w http.ResponseWriter, _ *http.Request) {
	views := make([]presetView, 0)
	for _, p := range d.Lights.Presets() {
		views = append(views, toPresetView(p))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handlePresetSave(w http.ResponseWriter, r *http.Request) {
	var req presetRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	preset := light.NewPreset(req.ID, req.Name, req.Brightness, req.ColorTemp, req.Pan, req.Tilt)
	if err := d.Lights.SavePreset(preset); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPresetView(preset))
}

func (d Dependencies) handleLightSelectPreset(w http.ResponseWriter, r *http.Request) {
	var req selectPresetRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Lights.SelectPreset(chi.URLParam(r, "id"), req.PresetID); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"selected": req.PresetID})
}

func (d Dependencies) handleLightUpdatePreset(w http.ResponseWriter, r *http.Request) {
	var req presetRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	preset := light.NewPreset(req.ID, req.Name, req.Brightness, req.ColorTemp, req.Pan, req.Tilt)
	if err := d.Lights.UpdatePreset(chi.URLParam(r, "id"), preset); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toPresetView(preset))
}

func (d Dependencies) handleLightFollowSpot(w http.ResponseWriter, r *http.Request) {
	if err := d.Cues.FollowSpot(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"aimed": chi.URLParam(r, "id")})
}

func (d Dependencies) handleLightFade(w http.ResponseWriter, r *http.Request) {
	var req fadeRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	run, err := d.Cues.RunGradient(cue.Gradient{
		LightID: chi.URLParam(r, "id"), ToTemp: req.ToTemp, ToBright: req.ToBright,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (d Dependencies) handleLightCircuit(w http.ResponseWriter, r *http.Request) {
	var req circuitRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	id := chi.URLParam(r, "id")
	l, err := d.Lights.Get(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err := d.Lights.PowerCircuit(l.CircuitID, req.On); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"powered": req.On})
}
