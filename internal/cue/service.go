package cue

import (
	"stagectl/internal/audit"
	"stagectl/internal/hoist"
	"stagectl/internal/light"
	"stagectl/internal/quota"
	"stagectl/internal/store"
)

type Service struct {
	cues   *Registry
	hoists *hoist.Service
	lights *light.Service
	st     *store.Store
	aw     *audit.Writer
	guard  *hoist.CollisionGuard
	quotas *quota.Service
}

func NewService(
	cues *Registry,
	hoists *hoist.Service,
	lights *light.Service,
	st *store.Store,
	aw *audit.Writer,
	guard *hoist.CollisionGuard,
	quotas *quota.Service,
) *Service {
	return &Service{
		cues:   cues,
		hoists: hoists,
		lights: lights,
		st:     st,
		aw:     aw,
		guard:  guard,
		quotas: quotas,
	}
}

func (s *Service) Get(cueID string) (Cue, error) {
	return s.cues.Get(cueID)
}

func (s *Service) Create(c Cue) error {
	if err := s.cues.Add(c); err != nil {
		return err
	}
	created, _ := s.cues.Get(c.ID)
	return s.st.SaveCue(c.ID, created)
}

func (s *Service) Restore() error {
	ids, err := s.st.CueIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		var c Cue
		if err := s.st.LoadCue(id, &c); err != nil {
			continue
		}
		_ = s.cues.Add(c)
	}
	return nil
}

func (s *Service) All() []Cue {
	return s.cues.All()
}

func (s *Service) Count() int {
	return s.cues.Count()
}

func (s *Service) NextNumber() int {
	return s.cues.NextNumber()
}

func (s *Service) CollisionPairCount() int {
	return s.guard.Count()
}

func (s *Service) LastCue() (string, error) {
	return s.st.LastCueID()
}
