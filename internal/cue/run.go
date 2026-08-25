package cue

import "fmt"

func (s *Service) Run(cueID string) error {
	c, err := s.cues.Get(cueID)
	if err != nil {
		return err
	}
	if err := s.quotas.ConsumeIfExists("cue-run", 1, c.ID); err != nil {
		return err
	}
	for _, move := range c.HoistMoves {
		if err := s.hoists.Seek(move.HoistID, move.Target); err != nil {
			return err
		}
		if err := s.st.SavePosition(move.HoistID, move.Target); err != nil {
			return err
		}
	}
	for _, lightID := range c.LightIDs {
		if err := s.applyLight(lightID); err != nil {
			return err
		}
	}
	c.Active = true
	if err := s.st.SaveCue(c.ID, c); err != nil {
		return err
	}
	if err := s.st.SaveLastCue(c.ID); err != nil {
		return err
	}
	_, err = s.aw.Record("cue", c.ID, "run")
	return err
}

func (s *Service) applyLight(lightID string) error {
	lt, err := s.lights.Get(lightID)
	if err != nil {
		return err
	}
	if !s.lights.IsPowered(lightID) {
		return fmt.Errorf("cue: light %s circuit is off", lightID)
	}
	preset, err := s.lights.Preset(lt.PresetID)
	if err != nil {
		return err
	}
	return s.lights.ApplyPreset(lightID, preset)
}
