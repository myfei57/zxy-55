package light

import "stagectl/internal/store"

type Service struct {
	reg   *Registry
	book  *PresetBook
	panel *CircuitPanel
	st    *store.Store
}

func NewService(reg *Registry, book *PresetBook, panel *CircuitPanel, st *store.Store) *Service {
	return &Service{reg: reg, book: book, panel: panel, st: st}
}

func (s *Service) Get(id string) (*Light, error) {
	return s.reg.Get(id)
}

func (s *Service) Update(l *Light) {
	s.reg.Update(l)
}

func (s *Service) SavePreset(p Preset) error {
	if err := s.book.Save(p); err != nil {
		return err
	}
	return s.st.SavePreset(p.ID, p)
}

func (s *Service) Preset(id string) (Preset, error) {
	p, ok := s.book.Get(id)
	if !ok {
		return Preset{}, store.NotFound("light preset " + id)
	}
	return p, nil
}

func (s *Service) SelectPreset(lightID, presetID string) error {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return err
	}
	if _, ok := s.book.Get(presetID); !ok {
		return store.NotFound("light preset " + presetID)
	}
	lt.PresetID = presetID
	if err := s.st.SaveLightPreset(lightID, presetID); err != nil {
		return err
	}
	lt.Touch()
	s.reg.Update(lt)
	return nil
}

func (s *Service) ApplyPreset(lightID string, preset Preset) error {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return err
	}
	lt.Brightness = preset.Brightness
	lt.ColorTemp = preset.ColorTemp
	lt.Pan = preset.Pan
	lt.Tilt = preset.Tilt
	lt.PresetID = preset.ID
	lt.Touch()
	s.reg.Update(lt)
	return nil
}

func (s *Service) AddCircuit(c Circuit) error {
	if _, err := s.reg.Get(c.LightID); err != nil {
		return err
	}
	s.panel.Add(c)
	return nil
}

func (s *Service) PowerCircuit(circuitID string, on bool) error {
	return s.panel.Power(circuitID, on)
}

func (s *Service) IsPowered(lightID string) bool {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return false
	}
	return s.panel.Powered(lt.CircuitID)
}

func (s *Service) Output(lightID string) (Output, error) {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return Output{}, err
	}
	return lt.Output(), nil
}

func (s *Service) Presets() []Preset {
	out := make([]Preset, 0, s.book.Count())
	for _, id := range s.book.IDs() {
		if p, ok := s.book.Get(id); ok {
			out = append(out, p)
		}
	}
	return out
}

func (s *Service) Restore() error {
	ids, err := s.st.PresetIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		var p Preset
		if err := s.st.LoadPreset(id, &p); err != nil {
			continue
		}
		_ = s.book.Save(p)
	}
	for _, lt := range s.reg.All() {
		var rev PresetRevision
		if err := s.st.LoadLightPresetRevision(lt.ID, &rev); err == nil {
			s.book.RestoreRevision(rev.PresetID, rev.Revision)
		}
		presetID, err := s.st.LoadLightPreset(lt.ID)
		if err != nil {
			continue
		}
		lt.PresetID = presetID
		s.reg.Update(lt)
	}
	return nil
}

func (s *Service) Count() int {
	return s.reg.Count()
}

func (s *Service) All() []*Light {
	return s.reg.All()
}

func (s *Service) CircuitCount() int {
	return s.panel.Count()
}
