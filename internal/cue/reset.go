package cue

func (s *Service) Reset() error {
	for _, c := range s.cues.All() {
		c.Active = false
		s.cues.Update(c)
	}
	if err := s.st.ClearCueJournal(); err != nil {
		return err
	}
	return s.st.ClearLastCue()
}
