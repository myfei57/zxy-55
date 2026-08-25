package console

import (
	"time"

	"stagectl/internal/audit"
	"stagectl/internal/cue"
	"stagectl/internal/hoist"
	"stagectl/internal/lift"
	"stagectl/internal/light"
	"stagectl/internal/ns"
	"stagectl/internal/quota"
	"stagectl/internal/stage"
	"stagectl/internal/track"
)

type entityRequest struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	ZoneID string `json:"zone_id"`
}

type zoneRequest struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type moveRequest struct {
	Target float64 `json:"target"`
	Steps  int     `json:"steps"`
}

type overloadRequest struct {
	Source string `json:"source"`
}

type lockoutRequest struct {
	Reason string `json:"reason"`
}

type presetRequest struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Brightness int     `json:"brightness"`
	ColorTemp  int     `json:"color_temp"`
	Pan        float64 `json:"pan"`
	Tilt       float64 `json:"tilt"`
}

type selectPresetRequest struct {
	PresetID string `json:"preset_id"`
}

type fadeRequest struct {
	ToTemp   int `json:"to_temp"`
	ToBright int `json:"to_bright"`
}

type circuitRequest struct {
	On bool `json:"on"`
}

type cueRequest struct {
	Name       string          `json:"name"`
	SceneryID  string          `json:"scenery_id"`
	HoistMoves []cue.HoistMove `json:"hoist_moves"`
	LightIDs   []string        `json:"light_ids"`
}

type dispatchRequest struct {
	IDs     []string           `json:"ids"`
	Targets map[string]float64 `json:"targets"`
}

type gradientRequest struct {
	LightID  string `json:"light_id"`
	ToTemp   int    `json:"to_temp"`
	ToBright int    `json:"to_bright"`
}

type eStopRequest struct {
	On bool `json:"on"`
}

type interlockRequest struct {
	LiftID string `json:"lift_id"`
	ZoneID string `json:"zone_id"`
}

type maintenanceReleaseRequest struct {
	LiftID string `json:"lift_id"`
	Reason string `json:"reason"`
}

type overloadResetRequest struct {
	HoistID string `json:"hoist_id"`
	Source  string `json:"source"`
}

type trackRequest struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	RailLength float64 `json:"rail_length"`
}

type mappingRequest struct {
	Length float64         `json:"length"`
	Zones  []track.ZoneRef `json:"zones"`
}

type wagonMoveRequest struct {
	Position float64 `json:"position"`
}

type quotaRequest struct {
	Amount int    `json:"amount"`
	Reason string `json:"reason"`
}

type sceneryRequest struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Level float64 `json:"level"`
}

type entityView struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`
	Name    string    `json:"name"`
	ZoneID  string    `json:"zone_id"`
	Updated time.Time `json:"updated"`
}

type zoneView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type hoistView struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	ZoneID      string  `json:"zone_id"`
	Position    float64 `json:"position"`
	Target      float64 `json:"target"`
	Load        float64 `json:"load"`
	MaxLoad     float64 `json:"max_load"`
	LoadRatio   float64 `json:"load_ratio"`
	Enabled     bool    `json:"enabled"`
	Overload    bool    `json:"overload"`
	LatchSource string  `json:"latch_source"`
}

type liftView struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	ZoneID  string  `json:"zone_id"`
	Level   float64 `json:"level"`
	Locked  bool    `json:"locked"`
	Lockout bool    `json:"lockout"`
	Moving  bool    `json:"moving"`
}

type lightView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	ZoneID     string  `json:"zone_id"`
	PresetID   string  `json:"preset_id"`
	Brightness int     `json:"brightness"`
	ColorTemp  int     `json:"color_temp"`
	Pan        float64 `json:"pan"`
	Tilt       float64 `json:"tilt"`
}

type presetView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Brightness int     `json:"brightness"`
	ColorTemp  int     `json:"color_temp"`
	Pan        float64 `json:"pan"`
	Tilt       float64 `json:"tilt"`
}

type cueView struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Number     int             `json:"number"`
	SceneryID  string          `json:"scenery_id"`
	HoistMoves []cue.HoistMove `json:"hoist_moves"`
	LightIDs   []string        `json:"light_ids"`
	Active     bool            `json:"active"`
}

type wagonView struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	TrackID  string  `json:"track_id"`
	Position float64 `json:"position"`
	ZoneID   string  `json:"zone_id"`
}

type trackView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	RailLength float64 `json:"rail_length"`
}

type quotaView struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Limit int     `json:"limit"`
	Used  int     `json:"used"`
	Ratio float64 `json:"ratio"`
}

type auditView struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Source  string    `json:"source"`
	Subject string    `json:"subject"`
	Action  string    `json:"action"`
}

type sceneryView struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Level float64 `json:"level"`
}

func toEntityView(e ns.Entity) entityView {
	return entityView{ID: e.ID, Kind: string(e.Kind), Name: e.Name, ZoneID: e.ZoneID, Updated: e.Updated}
}

func toZoneView(z ns.Zone) zoneView {
	return zoneView{ID: z.ID, Name: z.Name, Color: z.Color}
}

func toHoistView(h *hoist.Hoist) hoistView {
	return hoistView{
		ID: h.ID, Name: h.Name, ZoneID: h.ZoneID,
		Position: h.Position, Target: h.Target,
		Load: h.Load, MaxLoad: h.MaxLoad,
		LoadRatio: h.LoadRatio(), Enabled: h.IsEnabled(),
		Overload: h.IsOverloaded(), LatchSource: h.Latch.Source(),
	}
}

func toLiftView(l *lift.Lift) liftView {
	return liftView{
		ID: l.ID, Name: l.Name, ZoneID: l.ZoneID,
		Level: l.Level, Locked: l.Locked, Lockout: l.Lockout, Moving: l.Moving,
	}
}

func toLightView(l *light.Light) lightView {
	return lightView{
		ID: l.ID, Name: l.Name, ZoneID: l.ZoneID,
		PresetID: l.PresetID, Brightness: l.Brightness, ColorTemp: l.ColorTemp,
		Pan: l.Pan, Tilt: l.Tilt,
	}
}

func toPresetView(p light.Preset) presetView {
	return presetView{
		ID: p.ID, Name: p.Name, Brightness: p.Brightness,
		ColorTemp: p.ColorTemp, Pan: p.Pan, Tilt: p.Tilt,
	}
}

func toCueView(c cue.Cue) cueView {
	return cueView{
		ID: c.ID, Name: c.Name, Number: c.Number,
		SceneryID: c.SceneryID, HoistMoves: c.HoistMoves,
		LightIDs: c.LightIDs, Active: c.Active,
	}
}

func toWagonView(w track.Wagon) wagonView {
	return wagonView{ID: w.ID, Name: w.Name, TrackID: w.TrackID, Position: w.Position, ZoneID: w.ZoneID}
}

func toTrackView(t track.Track) trackView {
	return trackView{ID: t.ID, Name: t.Name, RailLength: t.RailLength}
}

func toQuotaView(q quota.Quota) quotaView {
	return quotaView{ID: q.ID, Name: q.Name, Limit: q.Limit, Used: q.Used, Ratio: q.UsedRatio()}
}

func toAuditView(r audit.Record) auditView {
	return auditView{ID: r.ID, At: r.At, Source: r.Source, Subject: r.Subject, Action: r.Action}
}

func toSceneryView(s stage.Scenery) sceneryView {
	return sceneryView{ID: s.ID, Name: s.Name, Level: s.Level}
}
