package hoist

import (
	"fmt"
	"time"
)

type OverloadLatch struct {
	latched bool
	source  string
}

func NewOverloadLatch() *OverloadLatch {
	return &OverloadLatch{}
}

func (l *OverloadLatch) Trip(source string) {
	l.latched = true
	l.source = source
}

func (l *OverloadLatch) Clear() {
	l.latched = false
	l.source = ""
}

func (l *OverloadLatch) IsLatched() bool {
	return l.latched
}

func (l *OverloadLatch) Source() string {
	return l.source
}

func (h *Hoist) TripOverload(source string) {
	h.Overload = true
	h.Latch.Trip(source)
	h.Touch()
}

func (h *Hoist) IsOverloaded() bool {
	return h.Overload || h.Latch.IsLatched()
}

type OverloadReset struct {
	HoistID   string
	Source    string
	Confirmed bool
	At        time.Time
}

func (h *Hoist) ApplyReset(reset OverloadReset) error {
	if reset.HoistID != h.ID {
		return fmt.Errorf("overload reset belongs to %s not %s", reset.HoistID, h.ID)
	}
	if !reset.Confirmed {
		return fmt.Errorf("overload reset for %s is not confirmed", h.ID)
	}
	if reset.Source == "" {
		return fmt.Errorf("overload reset for %s has empty source", h.ID)
	}
	h.Latch.Clear()
	h.Overload = false
	h.Touch()
	return nil
}
