package track

import "fmt"

type Wagon struct {
	ID       string
	Name     string
	TrackID  string
	Position float64
	ZoneID   string
}

func NewWagon(id, name, trackID, zoneID string) Wagon {
	return Wagon{ID: id, Name: name, TrackID: trackID, ZoneID: zoneID}
}

func (w *Wagon) MoveTo(position float64) {
	w.Position = position
}

type Registry struct {
	items map[string]Wagon
	order []string
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]Wagon{}}
}

func (r *Registry) Add(w Wagon) error {
	if _, exists := r.items[w.ID]; exists {
		return fmt.Errorf("wagon %s already registered", w.ID)
	}
	r.items[w.ID] = w
	r.order = append(r.order, w.ID)
	return nil
}

func (r *Registry) Update(w Wagon) {
	r.items[w.ID] = w
}

func (r *Registry) Get(id string) (Wagon, error) {
	w, ok := r.items[id]
	if !ok {
		return Wagon{}, fmt.Errorf("wagon %s not found", id)
	}
	return w, nil
}

func (r *Registry) All() []Wagon {
	out := make([]Wagon, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *Registry) Count() int {
	return len(r.items)
}
