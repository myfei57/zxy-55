package cue

import "fmt"

type Registry struct {
	items map[string]Cue
	order []string
	next  int
}

func NewRegistry() *Registry {
	return &Registry{items: map[string]Cue{}}
}

func (r *Registry) Add(c Cue) error {
	if c.ID == "" {
		return fmt.Errorf("cue: id is empty")
	}
	if _, exists := r.items[c.ID]; exists {
		return fmt.Errorf("cue %s already registered", c.ID)
	}
	if c.Number == 0 {
		r.next++
		c.Number = r.next
	}
	if c.Number > r.next {
		r.next = c.Number
	}
	r.items[c.ID] = c
	r.order = append(r.order, c.ID)
	return nil
}

func (r *Registry) Get(id string) (Cue, error) {
	c, ok := r.items[id]
	if !ok {
		return Cue{}, fmt.Errorf("cue %s not found", id)
	}
	return c, nil
}

func (r *Registry) Update(c Cue) {
	r.items[c.ID] = c
}

func (r *Registry) All() []Cue {
	out := make([]Cue, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id])
	}
	return out
}

func (r *Registry) Count() int {
	return len(r.items)
}

func (r *Registry) NextNumber() int {
	return r.next + 1
}
