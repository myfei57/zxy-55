package safety

func (s *System) ReleaseMaintenance(liftID, reason string) error {
	state, err := s.lifts.ReleaseMaintenance(liftID, reason)
	if err != nil {
		return err
	}
	_, err = s.aw.Record("safety", liftID, "maintenance-release:"+reason+"/"+state.Reason)
	return err
}
