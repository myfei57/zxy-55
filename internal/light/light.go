package light

import "time"

type Light struct {
	ID         string
	Name       string
	ZoneID     string
	PresetID   string
	CircuitID  string
	Brightness int
	ColorTemp  int
	Pan        float64
	Tilt       float64
	FadeActive bool
	Updated    time.Time
}

func NewLight(id, name, zoneID string) *Light {
	return &Light{
		ID:      id,
		Name:    name,
		ZoneID:  zoneID,
		Updated: time.Now().UTC(),
	}
}

func (l *Light) Touch() {
	l.Updated = time.Now().UTC()
}

func (l *Light) Output() Output {
	return Output{
		LightID:    l.ID,
		Brightness: l.Brightness,
		ColorTemp:  l.ColorTemp,
		Pan:        l.Pan,
		Tilt:       l.Tilt,
	}
}
