package light

import "fmt"

type Registry struct {
	items map[string]*Light
	order []string
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]*Light{}}
}

func (r *Registry) Add(l *Light) error {
	if _, exists := r.items[l.ID]; exists {
		return fmt.Errorf("light %s already registered", l.ID)
	}
	r.items[l.ID] = l
	r.order = append(r.order, l.ID)
	return nil
}

func (r *Registry) Update(l *Light) {
	r.items[l.ID] = l
}

func (r *Registry) Get(id string) (*Light, error) {
	l, ok := r.items[id]
	if !ok {
		return nil, fmt.Errorf("light %s not found", id)
	}
	return l, nil
}

func (r *Registry) All() []*Light {
	out := make([]*Light, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *Registry) Count() int {
	return len(r.items)
}
