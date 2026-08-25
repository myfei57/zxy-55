package console

import (
	"net/http"
	"strconv"

	"stagectl/internal/audit"
	"stagectl/internal/ns"
	"stagectl/internal/stage"

	"github.com/go-chi/chi/v5"
)

func (d Dependencies) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"stage":          d.Stage.Name,
		"area":           d.Stage.Area(),
		"entities":       d.Entities.Count(),
		"zones":          d.Zones.Count(),
		"hoists":         d.Hoists.Count(),
		"lifts":          d.Lifts.Count(),
		"lights":         d.Lights.Count(),
		"cues":           d.Cues.Count(),
		"quotas":         len(d.Quota.All()),
		"ledger":         d.Quota.LedgerCount(),
		"audit":          d.Audit.Count(),
		"scenery":        d.Scenery.Count(),
		"e_stop":         d.Safety.IsEStop(),
		"collision_pairs": d.Cues.CollisionPairCount(),
		"circuits":       d.Lights.CircuitCount(),
		"lockouts":       d.Safety.LockoutCount(),
		"max_hoist_move": d.Limits.MaxHoistMoves,
		"max_wagon_move": d.Limits.MaxWagonMoves,
	})
}

func (d Dependencies) handleEntitiesList(w http.ResponseWriter, r *http.Request) {
	kind := ns.Kind(r.URL.Query().Get("kind"))
	if name := r.URL.Query().Get("name"); name != "" {
		e, ok := d.Entities.FindByName(name)
		if !ok {
			writeError(w, http.StatusNotFound, errNotFound("entity"))
			return
		}
		writeJSON(w, http.StatusOK, []entityView{toEntityView(e)})
		return
	}
	views := make([]entityView, 0)
	for _, e := range d.Entities.All(kind) {
		views = append(views, toEntityView(e))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleEntityRegister(w http.ResponseWriter, r *http.Request) {
	var req entityRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	e := ns.NewEntity(ns.Kind(req.Kind), req.Name, req.ZoneID)
	if err := d.Entities.Register(e); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, toEntityView(e))
}

func (d Dependencies) handleEntityGet(w http.ResponseWriter, r *http.Request) {
	e, ok := d.Entities.Lookup(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound("entity"))
		return
	}
	writeJSON(w, http.StatusOK, toEntityView(e))
}

func (d Dependencies) handleEntityUpdate(w http.ResponseWriter, r *http.Request) {
	var req entityRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	e, ok := d.Entities.Lookup(chi.URLParam(r, "id"))
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound("entity"))
		return
	}
	e.Name = req.Name
	e.ZoneID = req.ZoneID
	if err := d.Entities.Update(e); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, toEntityView(e))
}

func (d Dependencies) handleEntityRemove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := d.Entities.Remove(id); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"removed": id})
}

func (d Dependencies) handleZonesList(w http.ResponseWriter, _ *http.Request) {
	views := make([]zoneView, 0, d.Zones.Count())
	for _, z := range d.Zones.All() {
		views = append(views, toZoneView(z))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleZoneAdd(w http.ResponseWriter, r *http.Request) {
	var req zoneRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	z := ns.NewZone(req.ID, req.Name, req.Color)
	d.Zones.Add(z)
	d.Safety.AddZone(z.ID)
	writeJSON(w, http.StatusCreated, toZoneView(z))
}

func (d Dependencies) handleZoneEntities(w http.ResponseWriter, r *http.Request) {
	zoneID := chi.URLParam(r, "id")
	zone, ok := d.Zones.Get(zoneID)
	if !ok {
		writeError(w, http.StatusNotFound, errNotFound("zone"))
		return
	}
	views := make([]entityView, 0)
	for _, e := range d.Entities.All("") {
		if zone.Contains(e) {
			views = append(views, toEntityView(e))
		}
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleSceneryList(w http.ResponseWriter, _ *http.Request) {
	views := make([]sceneryView, 0, d.Scenery.Count())
	for _, item := range d.Scenery.All() {
		views = append(views, toSceneryView(item))
	}
	writeJSON(w, http.StatusOK, views)
}

func (d Dependencies) handleSceneryAdd(w http.ResponseWriter, r *http.Request) {
	var req sceneryRequest
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	d.Scenery.Add(stage.NewScenery(req.ID, req.Name, req.Level))
	writeJSON(w, http.StatusCreated, toSceneryView(stage.NewScenery(req.ID, req.Name, req.Level)))
}

func (d Dependencies) handleSceneryNearest(w http.ResponseWriter, r *http.Request) {
	level, err := strconv.ParseFloat(r.URL.Query().Get("level"), 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	item, distance := d.Scenery.Nearest(level)
	writeJSON(w, http.StatusOK, map[string]any{"scenery": toSceneryView(item), "distance": distance})
}

func (d Dependencies) handleAuditList(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	subject := r.URL.Query().Get("subject")
	var records []audit.Record
	if source == "" && subject == "" {
		records = d.Audit.All()
	} else {
		records = d.Audit.Query(source, subject)
	}
	views := make([]auditView, 0, len(records))
	for _, record := range records {
		views = append(views, toAuditView(record))
	}
	writeJSON(w, http.StatusOK, views)
}
