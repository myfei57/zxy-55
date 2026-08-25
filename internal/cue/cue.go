package cue

type HoistMove struct {
	HoistID string  `json:"hoist_id"`
	Target  float64 `json:"target"`
}

type Cue struct {
	ID         string
	Name       string
	Number     int
	SceneryID  string
	HoistMoves []HoistMove
	LightIDs   []string
	Active     bool
}

func NewCue(id, name string, number int) Cue {
	return Cue{ID: id, Name: name, Number: number}
}

