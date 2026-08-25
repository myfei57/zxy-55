package safety

func (s *System) InterlockRelease(liftID, zoneID string) error {
	// Safety interlock: confirm the personnel clearance zone is empty BEFORE
	// releasing the mechanical lock. Releasing the lock first would allow the
	// lift to move while workers may still be in the danger zone.
	if err := s.RequireZoneClear(zoneID); err != nil {
		return err
	}
	if err := s.lifts.Release(liftID); err != nil {
		return err
	}
	_, err := s.aw.Record("safety", liftID, "interlock-release")
	return err
}
