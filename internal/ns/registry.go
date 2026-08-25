package ns

import (
	"fmt"
	"sort"
	"sync"
)

type Registry struct {
	mu       sync.Mutex
	entities map[string]Entity
	byName   map[string]string
}

func NewRegistry() *Registry {
	return &Registry{entities: map[string]Entity{}, byName: map[string]string{}}
}

func (r *Registry) Register(e Entity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := e.Validate(); err != nil {
		return err
	}
	if _, exists := r.entities[e.ID]; exists {
		return fmt.Errorf("ns: entity %s already registered", e.ID)
	}
	if old, exists := r.byName[e.Name]; exists && old != e.ID {
		return fmt.Errorf("ns: name %s already used by %s", e.Name, old)
	}
	r.entities[e.ID] = e
	r.byName[e.Name] = e.ID
	return nil
}

func (r *Registry) Update(e Entity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.entities[e.ID]; !exists {
		return fmt.Errorf("ns: entity %s not registered", e.ID)
	}
	if old, exists := r.byName[e.Name]; exists && old != e.ID {
		return fmt.Errorf("ns: name %s already used by %s", e.Name, old)
	}
	e = e.Touch()
	r.entities[e.ID] = e
	r.byName[e.Name] = e.ID
	return nil
}

func (r *Registry) Lookup(id string) (Entity, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entities[id]
	return e, ok
}

func (r *Registry) FindByName(name string) (Entity, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id, ok := r.byName[name]
	if !ok {
		return Entity{}, false
	}
	e, ok := r.entities[id]
	return e, ok
}

func (r *Registry) All(kind Kind) []Entity {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entity, 0, len(r.entities))
	for _, e := range r.entities {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (r *Registry) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entities[id]
	if !ok {
		return fmt.Errorf("ns: entity %s not registered", id)
	}
	delete(r.entities, id)
	delete(r.byName, e.Name)
	return nil
}

func (r *Registry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.entities)
}
