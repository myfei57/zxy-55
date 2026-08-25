package cue

func (s *Service) Reset() error {
	lastID, err := s.st.LastCueID()
	if err == nil && lastID != "" {
		_ = s.Run(lastID)
	}
	for _, c := range s.cues.All() {
		c.Active = false
		s.cues.Update(c)
	}
	return s.st.ClearLastCue()
}
