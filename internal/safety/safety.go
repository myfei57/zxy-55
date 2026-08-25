package safety

import (
	"fmt"

	"stagectl/internal/audit"
	"stagectl/internal/hoist"
	"stagectl/internal/lift"
	"stagectl/internal/stage"
)

type System struct {
	hoists     *hoist.Service
	lifts      *lift.Service
	aw         *audit.Writer
	stageNow   *stage.Stage
	eStop      bool
	stageClear bool
	zones      map[string]bool
}

func NewSystem(
	hoists *hoist.Service,
	lifts *lift.Service,
	aw *audit.Writer,
	stageNow *stage.Stage,
) *System {
	return &System{
		hoists:   hoists,
		lifts:    lifts,
		aw:       aw,
		stageNow: stageNow,
		zones:    map[string]bool{},
	}
}

func (s *System) SetEStop(on bool) error {
	s.eStop = on
	if on {
		for _, h := range s.hoists.All() {
			h.SetEnabled(false)
			s.hoists.Update(h)
		}
	}
	_, err := s.aw.Record("safety", "stage", fmt.Sprintf("e-stop:%t", on))
	return err
}

func (s *System) IsEStop() bool {
	return s.eStop
}

func (s *System) AddZone(zoneID string) {
	s.zones[zoneID] = false
}

func (s *System) ConfirmZone(zoneID string) error {
	if _, ok := s.zones[zoneID]; !ok {
		return fmt.Errorf("safety: zone %s is unknown", zoneID)
	}
	s.zones[zoneID] = true
	return nil
}

func (s *System) ZoneClear(zoneID string) bool {
	return s.zones[zoneID]
}

func (s *System) RequireZoneClear(zoneID string) error {
	if !s.zones[zoneID] {
		return fmt.Errorf("safety: zone %s is not confirmed clear", zoneID)
	}
	return nil
}

func (s *System) ConfirmStageClear() error {
	s.stageClear = true
	s.stageNow.SetClear(true)
	_, err := s.aw.Record("safety", "stage", "confirm-clear")
	return err
}

func (s *System) RequireStageClear() error {
	if !s.stageClear {
		return fmt.Errorf("safety: stage is not confirmed clear")
	}
	return nil
}

func (s *System) Lockouts() []lift.Lockout {
	return s.lifts.Lockouts()
}

func (s *System) LockoutCount() int {
	return s.lifts.LockoutCount()
}
