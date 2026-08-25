package safety

import "fmt"

type InterlockRequest struct {
	LiftID string
	ZoneID string
}

func (s *System) prepareInterlock(req InterlockRequest) error {
	if _, ok := s.zones[req.ZoneID]; !ok {
		return fmt.Errorf("safety: zone %s is unknown", req.ZoneID)
	}
	if err := s.RequireZoneClear(req.ZoneID); err != nil {
		return err
	}
	if _, err := s.lifts.Get(req.LiftID); err != nil {
		return err
	}
	return nil
}

func (s *System) finalizeInterlock(req InterlockRequest) error {
	l, err := s.lifts.Get(req.LiftID)
	if err != nil {
		return err
	}
	if err := l.ReleaseInterlocked(req.ZoneID); err != nil {
		return err
	}
	s.lifts.Update(l)
	_, err = s.aw.Record("safety", req.LiftID, "interlock-release:"+req.ZoneID)
	return err
}

func (s *System) InterlockRelease(liftID, zoneID string) error {
	req := InterlockRequest{LiftID: liftID, ZoneID: zoneID}
	if err := s.prepareInterlock(req); err != nil {
		return err
	}
	return s.finalizeInterlock(req)
}
