package hoist

import (
	"time"

	"stagectl/internal/store"
)

type Service struct {
	reg *Registry
	st  *store.Store
}

func NewService(reg *Registry, st *store.Store) *Service {
	return &Service{reg: reg, st: st}
}

func (s *Service) Get(id string) (*Hoist, error) {
	return s.reg.Get(id)
}

func (s *Service) Update(h *Hoist) {
	s.reg.Update(h)
}

func (s *Service) Seek(id string, target float64) error {
	h, err := s.reg.Get(id)
	if err != nil {
		return err
	}
	if err := h.Seek(target); err != nil {
		return err
	}
	s.reg.Update(h)
	return nil
}

func (s *Service) Restore() error {
	for _, h := range s.reg.All() {
		if !s.st.Exists("positions/" + h.ID + ".json") {
			continue
		}
		var receipt PositionReceipt
		if err := s.st.LoadPositionReceipt(h.ID, &receipt); err == nil {
			if err := receipt.Validate(h); err == nil {
				h.Position = receipt.Target
				h.Target = receipt.Target
				h.Touch()
				s.reg.Update(h)
				continue
			}
		}
		target, err := s.st.LoadPosition(h.ID)
		if err != nil {
			continue
		}
		if err := h.Seek(target); err != nil {
			return err
		}
		s.reg.Update(h)
	}
	for _, h := range s.reg.All() {
		latched, err := s.st.LoadLatch(h.ID)
		if err != nil || !latched {
			continue
		}
		h.TripOverload("restore")
		s.reg.Update(h)
	}
	return nil
}

func (s *Service) TripOverload(id, source string) error {
	h, err := s.reg.Get(id)
	if err != nil {
		return err
	}
	h.TripOverload(source)
	s.reg.Update(h)
	return s.st.SaveLatch(id, true)
}

func (s *Service) ResetOverload(id, source string) (OverloadReset, error) {
	h, err := s.reg.Get(id)
	if err != nil {
		return OverloadReset{}, err
	}
	reset := OverloadReset{HoistID: id, Source: source, Confirmed: true, At: time.Now().UTC()}
	if err := h.ApplyReset(reset); err != nil {
		return OverloadReset{}, err
	}
	s.reg.Update(h)
	if err := s.st.SaveLatch(id, false); err != nil {
		return OverloadReset{}, err
	}
	return reset, nil
}

func (s *Service) All() []*Hoist {
	return s.reg.All()
}

func (s *Service) Count() int {
	return s.reg.Count()
}
