package safety

func (s *System) ResetOverload(hoistID, source string) error {
	reset, err := s.hoists.ResetOverload(hoistID, source)
	if err != nil {
		return err
	}
	_, err = s.aw.Record("safety", hoistID, "overload-reset:"+reset.Source)
	return err
}
