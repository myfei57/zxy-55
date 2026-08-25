package safety

func (s *System) ReleaseEStop() error {
	s.eStop = false
	for _, h := range s.hoists.All() {
		h.SetEnabled(true)
		s.hoists.Update(h)
	}
	if err := s.RequireStageClear(); err != nil {
		return err
	}
	_, err := s.aw.Record("safety", "stage", "e-stop-release")
	return err
}
