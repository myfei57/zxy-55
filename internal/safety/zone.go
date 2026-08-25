package safety

func (s *System) InterlockRelease(liftID, zoneID string) error {
	if err := s.lifts.Release(liftID); err != nil {
		return err
	}
	if err := s.RequireZoneClear(zoneID); err != nil {
		return err
	}
	_, err := s.aw.Record("safety", liftID, "interlock-release")
	return err
}
