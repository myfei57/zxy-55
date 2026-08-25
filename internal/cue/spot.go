package cue

func (s *Service) FollowSpot(lightID string) error {
	if _, err := s.lights.RefreshPreset(lightID); err != nil {
		return err
	}
	return nil
}
