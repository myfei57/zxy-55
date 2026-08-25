package lift

import "fmt"

type Registry struct {
	items map[string]*Lift
	order []string
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]*Lift{}}
}

func (r *Registry) Add(l *Lift) error {
	if _, exists := r.items[l.ID]; exists {
		return fmt.Errorf("lift %s already registered", l.ID)
	}
	r.items[l.ID] = l
	r.order = append(r.order, l.ID)
	return nil
}

func (r *Registry) Update(l *Lift) {
	r.items[l.ID] = l
}

func (r *Registry) Get(id string) (*Lift, error) {
	l, ok := r.items[id]
	if !ok {
		return nil, fmt.Errorf("lift %s not found", id)
	}
	return l, nil
}

func (r *Registry) All() []*Lift {
	out := make([]*Lift, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *Registry) Count() int {
	return len(r.items)
}
