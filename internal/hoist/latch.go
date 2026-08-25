package hoist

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

