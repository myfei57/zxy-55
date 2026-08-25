package cue

// Reset clears the active cue state without replaying any cue.
// It must never re-run a cue: driving hoists back to their last stored
// positions during a reset caused an unintended scenery drop after console
// restarts, which is a serious stage-safety hazard. Reset only deactivates
// cues and clears the "last cue" marker.
func (s *Service) Reset() error {
	for _, c := range s.cues.All() {
		if !c.Active {
			continue
		}
		c.Active = false
		if err := s.st.SaveCue(c.ID, c); err != nil {
			return err
		}
		s.cues.Update(c)
	}
	if err := s.st.ClearLastCue(); err != nil {
		return err
	}
	_, err := s.aw.Record("cue", "all", "reset")
	return err
}
