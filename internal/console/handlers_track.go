package console

import (
	"net/http"

	"stagectl/internal/track"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleTracksList(w http.ResponseWriter, _ *http.Request) {
	views := make([]trackView, 0)
	for _, t := range d.Track.Tracks() {
		views = append(views, toTrackView(t))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleTrackAdd(w http.ResponseWriter, r *http.Request) {
	var req trackRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := d.Track.AddTrack(track.NewTrack(req.ID, req.Name, req.RailLength)); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTrackView(track.NewTrack(req.ID, req.Name, req.RailLength)))
}

func (d Dependencies) handleTrackMapping(w http.ResponseWriter, r *http.Request) {
	trackID := chi.URLParam(r, "id")
	if _, err := d.Track.GetTrack(trackID); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	mapping, err := d.Track.Mapping(trackID)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, mapping)
}

func (d Dependencies) handleTrackInstallMapping(w http.ResponseWriter, r *http.Request) {
	var req mappingRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	mapping := track.Mapping{Length: req.Length, Zones: req.Zones}
	if err := d.Track.InstallMapping(chi.URLParam(r, "id"), mapping); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	revision, err := d.Track.Revision(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := d.Locator.Sync(mapping, revision); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, mapping)
}

func (d Dependencies) handleTrackExtend(w http.ResponseWriter, r *http.Request) {
	var req mappingRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	trackID := chi.URLParam(r, "id")
	if err := d.Track.ExtendRail(trackID, req.Length, req.Zones); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	mapping, err := d.Track.Mapping(trackID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	revision, err := d.Track.Revision(trackID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if err := d.Locator.Sync(mapping, revision); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, mapping)
}

func (d Dependencies) handleWagonsList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, wagonsView(d))
}

func (d Dependencies) handleWagonMove(w http.ResponseWriter, r *http.Request) {
	var req wagonMoveRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	wagon, err := d.Track.GetWagon(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	wagon.MoveTo(req.Position)
	zone := d.Locator.Locate(wagon.Position)
	wagon.ZoneID = zone.ID
	d.Track.UpdateWagon(wagon)
	writeJSON(w, http.StatusOK, toWagonView(wagon))
}

func wagonsView(d Dependencies) []wagonView {
	wagons := d.Track.Wagons()
	views := make([]wagonView, 0, len(wagons))
	for _, w := range wagons {
		views = append(views, toWagonView(w))
	}
	return views
}
