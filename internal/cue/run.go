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
	// Persist each hoist target before moving it. If the move executes first and
	// power is lost before SavePosition lands, the on-disk target is stale: on
	// restart Restore() drives the hoist back to the old target, which can drive
	// it through a curtain or another bar (the collision alarm scenario). By
	// writing the target first, the on-disk target always leads the physical
	// position, so a mid-sequence outage replays the same forward move instead
	// of reversing into scenery.
	for _, move := range c.HoistMoves {
		// Guard before persisting: Seek rejects a below-zero target, and writing
		// one to disk would later make Restore() fatally abort on the bad value.
		if move.Target < 0 {
			return fmt.Errorf("hoist %s target below zero", move.HoistID)
		}
		if err := s.st.SavePosition(move.HoistID, move.Target); err != nil {
			return err
		}
		if err := s.hoists.Seek(move.HoistID, move.Target); err != nil {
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
