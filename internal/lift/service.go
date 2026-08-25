package lift

import "stagectl/internal/store"

type Service struct {
	reg   *Registry
	board *LockoutBoard
	st    *store.Store
}

func NewService(reg *Registry, board *LockoutBoard, st *store.Store) *Service {
	return &Service{reg: reg, board: board, st: st}
}

func (s *Service) Get(id string) (*Lift, error) {
	return s.reg.Get(id)
}

func (s *Service) Update(l *Lift) {
	s.reg.Update(l)
}

func (s *Service) SetMaintenanceLockout(liftID, reason string) error {
	l, err := s.reg.Get(liftID)
	if err != nil {
		return err
	}
	s.board.Set(Lockout{LiftID: liftID, Reason: reason, Active: true})
	if err := s.st.SaveLockout(liftID, reason); err != nil {
		return err
	}
	l.Lockout = true
	l.Locked = true
	l.Touch()
	s.reg.Update(l)
	return nil
}

func (s *Service) ClearMaintenanceLockout(liftID string) error {
	l, err := s.reg.Get(liftID)
	if err != nil {
		return err
	}
	s.board.Clear(liftID)
	if err := s.st.ClearLockout(liftID); err != nil {
		return err
	}
	l.Lockout = false
	l.Locked = false
	l.Touch()
	s.reg.Update(l)
	return nil
}

func (s *Service) MoveTo(liftID string, level float64) error {
	l, err := s.reg.Get(liftID)
	if err != nil {
		return err
	}
	if err := l.MoveTo(level); err != nil {
		return err
	}
	s.reg.Update(l)
	return nil
}

func (s *Service) Release(liftID string) error {
	l, err := s.reg.Get(liftID)
	if err != nil {
		return err
	}
	if err := l.Release(); err != nil {
		return err
	}
	s.reg.Update(l)
	return nil
}


func (s *Service) Lockouts() []Lockout {
	return s.board.All()
}

func (s *Service) LockoutCount() int {
	return s.board.Count()
}

func (s *Service) Restore() error {
	ids, err := s.st.LockoutIDs()
	if err != nil {
		return err
	}
	for _, liftID := range ids {
		reason, err := s.st.LoadLockout(liftID)
		if err != nil {
			continue
		}
		s.board.Set(Lockout{LiftID: liftID, Reason: reason, Active: true})
	}
	for _, l := range s.reg.All() {
		l.Lockout = s.board.IsLocked(l.ID)
		l.Locked = s.board.IsLocked(l.ID)
		l.Touch()
		s.reg.Update(l)
	}
	return nil
}

func (s *Service) All() []*Lift {
	return s.reg.All()
}

func (s *Service) Count() int {
	return s.reg.Count()
}
