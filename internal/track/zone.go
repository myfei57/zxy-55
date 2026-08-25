package track

import "fmt"

type ZoneRef struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type Mapping struct {
	Length float64   `json:"length"`
	Zones  []ZoneRef `json:"zones"`
}

func (m Mapping) ZoneFor(position float64) ZoneRef {
	for _, zone := range m.Zones {
		if position >= zone.Start && position < zone.End {
			return zone
		}
	}
	if len(m.Zones) == 0 {
		return ZoneRef{}
	}
	first := m.Zones[0]
	if position < first.Start {
		return first
	}
	last := m.Zones[len(m.Zones)-1]
	return last
}

func (s *Service) InstallMapping(trackID string, mapping Mapping) error {
	if _, ok := s.tracks[trackID]; !ok {
		return fmt.Errorf("track %s not found", trackID)
	}
	if err := s.st.SaveMapping(trackID, mapping); err != nil {
		return err
	}
	s.mapping[trackID] = mapping
	return nil
}

func (s *Service) ExtendRail(trackID string, newLength float64, zones []ZoneRef) error {
	t, ok := s.tracks[trackID]
	if !ok {
		return fmt.Errorf("track %s not found", trackID)
	}
	t.RailLength = newLength
	s.tracks[trackID] = t
	mapping := Mapping{Length: newLength, Zones: zones}
	if err := s.st.SaveMapping(trackID, mapping); err != nil {
		return err
	}
	return nil
}

func (s *Service) Mapping(trackID string) (Mapping, error) {
	mapping, ok := s.mapping[trackID]
	if !ok {
		return Mapping{}, fmt.Errorf("track %s has no mapping", trackID)
	}
	return mapping, nil
}


