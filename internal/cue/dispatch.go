package cue

import "fmt"

func (s *Service) Dispatch(ids []string, targets map[string]float64) error {
	// 防碰撞校验必须先于任何吊杆放行：否则两杆已同时起跳，空中交叉时再报错
	// 已无可挽回，钢丝绳可能绞缠。先校验，确认安全后才允许 seek。
	for _, id := range ids {
		if _, ok := targets[id]; !ok {
			return fmt.Errorf("cue: missing target for %s", id)
		}
	}
	if err := s.guard.Check(ids); err != nil {
		return err
	}
	if err := s.quotas.ConsumeIfExists("hoist-dispatch", len(ids), "dispatch"); err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.hoists.Seek(id, targets[id]); err != nil {
			return err
		}
	}
	return nil
}
