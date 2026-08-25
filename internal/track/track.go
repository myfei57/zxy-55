package track

import (
	"fmt"

	"stagectl/internal/store"
)

type Track struct {
	ID         string
	Name       string
	RailLength float64
}

func NewTrack(id, name string, railLength float64) Track {
	return Track{ID: id, Name: name, RailLength: railLength}
}

type Service struct {
	st        *store.Store
	tracks    map[string]Track
	mapping   map[string]Mapping
	revisions map[string]MappingRevision
	wagons    *Registry
}

func NewService(st *store.Store, wagons *Registry) *Service {
	return &Service{
		st:        st,
		tracks:    map[string]Track{},
		mapping:   map[string]Mapping{},
		revisions: map[string]MappingRevision{},
		wagons:    wagons,
	}
}

func (s *Service) AddTrack(t Track) error {
	if _, exists := s.tracks[t.ID]; exists {
		return fmt.Errorf("track %s already exists", t.ID)
	}
	s.tracks[t.ID] = t
	return nil
}

func (s *Service) GetTrack(trackID string) (Track, error) {
	t, ok := s.tracks[trackID]
	if !ok {
		return Track{}, fmt.Errorf("track %s not found", trackID)
	}
	return t, nil
}

func (s *Service) Tracks() []Track {
	out := make([]Track, 0, len(s.tracks))
	for _, t := range s.tracks {
		out = append(out, t)
	}
	return out
}

func (s *Service) GetWagon(id string) (Wagon, error) {
	return s.wagons.Get(id)
}

func (s *Service) UpdateWagon(w Wagon) {
	s.wagons.Update(w)
}

func (s *Service) Wagons() []Wagon {
	return s.wagons.All()
}

func (s *Service) Restore() error {
	for trackID := range s.tracks {
		var mapping Mapping
		if err := s.st.LoadMapping(trackID, &mapping); err != nil {
			continue
		}
		s.mapping[trackID] = mapping
		var revision MappingRevision
		if err := s.st.LoadMappingRevision(trackID, &revision); err == nil {
			s.revisions[trackID] = revision
		}
	}
	return nil
}
