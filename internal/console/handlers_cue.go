package console

import (
	"net/http"
	"strconv"

	"stagectl/internal/cue"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleCuesList(w http.ResponseWriter, _ *http.Request) {
	views := make([]cueView, 0, d.Cues.Count())
	for _, c := range d.Cues.All() {
		views = append(views, toCueView(c))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleCueGet(w http.ResponseWriter, r *http.Request) {
	c, err := d.Cues.Get(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, toCueView(c))
}

func (d Dependencies) handleCueLast(w http.ResponseWriter, _ *http.Request) {
	lastID, err := d.Cues.LastCue()
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"last_cue": lastID})
}

func (d Dependencies) handleCueCreate(w http.ResponseWriter, r *http.Request) {
	var req cueRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if len(req.LightIDs) > d.Limits.MaxCueLights {
		writeError(w, http.StatusBadRequest, errLimits("cue lights", d.Limits.MaxCueLights))
		return
	}
	number := d.Cues.NextNumber()
	id := "cue-" + strconv.Itoa(number)
	c := cue.NewCue(id, req.Name, number)
	c.SceneryID = req.SceneryID
	c.HoistMoves = req.HoistMoves
	c.LightIDs = req.LightIDs
	if err := d.Cues.Create(c); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, toCueView(c))
}

func (d Dependencies) handleCueRun(w http.ResponseWriter, r *http.Request) {
	if err := d.Cues.Run(chi.URLParam(r, "id")); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run": chi.URLParam(r, "id")})
}

func (d Dependencies) handleCuesRestore(w http.ResponseWriter, _ *http.Request) {
	if err := d.Cues.Restore(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"restored": "cues"})
}

func (d Dependencies) handleCueDispatch(w http.ResponseWriter, r *http.Request) {
	var req dispatchRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Cues.Dispatch(req.IDs, req.Targets); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"dispatched": len(req.IDs)})
}

func (d Dependencies) handleCueGradient(w http.ResponseWriter, r *http.Request) {
	var req gradientRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	run, err := d.Cues.RunGradient(cue.Gradient{
		LightID: req.LightID, ToTemp: req.ToTemp, ToBright: req.ToBright,
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (d Dependencies) handleCueReset(w http.ResponseWriter, _ *http.Request) {
	if err := d.Cues.Reset(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"reset": "cues"})
}
