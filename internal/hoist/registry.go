package hoist

import "fmt"

type Registry struct {
	items map[string]*Hoist
	order []string
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]*Hoist{}}
}

func (r *Registry) Add(h *Hoist) error {
	if _, exists := r.items[h.ID]; exists {
		return fmt.Errorf("hoist %s already registered", h.ID)
	}
	r.items[h.ID] = h
	r.order = append(r.order, h.ID)
	return nil
}

func (r *Registry) Update(h *Hoist) {
	r.items[h.ID] = h
}

func (r *Registry) Get(id string) (*Hoist, error) {
	h, ok := r.items[id]
	if !ok {
		return nil, fmt.Errorf("hoist %s not found", id)
	}
	return h, nil
}

func (r *Registry) All() []*Hoist {
	out := make([]*Hoist, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *Registry) Count() int {
	return len(r.items)
}
