package cue

import "fmt"

func (s *Service) Dispatch(ids []string, targets map[string]float64) error {
	if err := s.quotas.ConsumeIfExists("hoist-dispatch", len(ids), "dispatch"); err != nil {
		return err
	}
	for _, id := range ids {
		target, ok := targets[id]
		if !ok {
			return fmt.Errorf("cue: missing target for %s", id)
		}
		if err := s.hoists.Seek(id, target); err != nil {
			return err
		}
	}
	if err := s.guard.Check(ids); err != nil {
		return err
	}
	return nil
}
