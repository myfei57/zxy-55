package hoist

import "time"

type Hoist struct {
	ID       string
	Name     string
	ZoneID   string
	Position float64
	Target   float64
	MaxLoad  float64
	Load     float64
	Enabled  bool
	Overload bool
	Latch    *OverloadLatch
	Updated  time.Time
}

func NewHoist(id, name, zoneID string, maxLoad float64) *Hoist {
	return &Hoist{
		ID:      id,
		Name:    name,
		ZoneID:  zoneID,
		MaxLoad: maxLoad,
		Enabled: true,
		Latch:   NewOverloadLatch(),
		Updated: time.Now().UTC(),
	}
}

func (h *Hoist) LoadRatio() float64 {
	if h.MaxLoad <= 0 {
		return 0
	}
	return h.Load / h.MaxLoad
}

func (h *Hoist) Touch() {
	h.Updated = time.Now().UTC()
}
