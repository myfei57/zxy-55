package cue

func (s *Service) FollowSpot(lightID string) error {
	lt, err := s.lights.Get(lightID)
	if err != nil {
		return err
	}
	preset, err := s.lights.Preset(lt.PresetID)
	if err != nil {
		return err
	}
	return s.lights.ApplyPreset(lightID, preset)
}
