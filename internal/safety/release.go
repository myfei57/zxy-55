package safety

func (s *System) ReleaseMaintenance(liftID, reason string) error {
	if _, err := s.lifts.Get(liftID); err != nil {
		return err
	}
	if err := s.lifts.ClearMaintenanceLockout(liftID); err != nil {
		return err
	}
	_, err := s.aw.Record("safety", liftID, "maintenance-release:"+reason)
	return err
}
