package cue

import (
	"fmt"

	"stagectl/internal/hoist"
)

func (s *Service) Dispatch(ids []string, targets map[string]float64) error {
	if err := s.quotas.ConsumeIfExists("hoist-dispatch", len(ids), "dispatch"); err != nil {
		return err
	}
	plan := hoist.DispatchPlan{IDs: ids, Targets: targets}
	if err := s.guard.Validate(plan); err != nil {
		return err
	}
	for _, id := range plan.IDs {
		target, ok := plan.Targets[id]
		if !ok {
			return fmt.Errorf("cue: missing target for %s", id)
		}
		if err := s.hoists.Seek(id, target); err != nil {
			return err
		}
	}
	return nil
}
