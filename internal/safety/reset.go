package safety

func (s *System) ResetOverload(hoistID, source string) error {
	h, err := s.hoists.Get(hoistID)
	if err != nil {
		return err
	}
	h.Latch.Clear()
	s.hoists.Update(h)
	_, err = s.aw.Record("safety", hoistID, "overload-reset:"+source)
	return err
}
