package track

import (
	"fmt"
	"time"
)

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
	_, err := s.RefreshMapping(trackID, mapping)
	return err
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
	_, err := s.RefreshMapping(trackID, mapping)
	return err
}

func (s *Service) Mapping(trackID string) (Mapping, error) {
	mapping, ok := s.mapping[trackID]
	if !ok {
		return Mapping{}, fmt.Errorf("track %s has no mapping", trackID)
	}
	return mapping, nil
}

type MappingRevision struct {
	TrackID   string
	Length    float64
	Revision  int
	AppliedAt time.Time
}

func (s *Service) RefreshMapping(trackID string, mapping Mapping) (MappingRevision, error) {
	t, ok := s.tracks[trackID]
	if !ok {
		return MappingRevision{}, fmt.Errorf("track %s not found", trackID)
	}
	if mapping.Length != t.RailLength {
		return MappingRevision{}, fmt.Errorf("track %s mapping length %v does not match rail %v", trackID, mapping.Length, t.RailLength)
	}
	if len(mapping.Zones) == 0 {
		return MappingRevision{}, fmt.Errorf("track %s mapping has no zones", trackID)
	}
	revision := s.revisions[trackID].Revision + 1
	rev := MappingRevision{
		TrackID:   trackID,
		Length:    mapping.Length,
		Revision:  revision,
		AppliedAt: time.Now().UTC(),
	}
	if err := s.st.SaveMappingRevision(trackID, rev); err != nil {
		return MappingRevision{}, err
	}
	s.revisions[trackID] = rev
	s.mapping[trackID] = mapping
	return rev, nil
}

func (s *Service) Revision(trackID string) (MappingRevision, error) {
	rev, ok := s.revisions[trackID]
	if !ok {
		return MappingRevision{}, fmt.Errorf("track %s has no mapping revision", trackID)
	}
	return rev, nil
}
