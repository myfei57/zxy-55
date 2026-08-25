package lift

import (
	"fmt"
	"time"
)

type Lockout struct {
	LiftID string
	Reason string
	Active bool
	Since  time.Time
}

type LockoutBoard struct {
	items map[string]Lockout
}

func NewLockoutBoard() *LockoutBoard {
	return &LockoutBoard{items: map[string]Lockout{}}
}

func (b *LockoutBoard) Set(l Lockout) {
	l.Active = true
	if l.Since.IsZero() {
		l.Since = time.Now().UTC()
	}
	b.items[l.LiftID] = l
}

func (b *LockoutBoard) IsLocked(liftID string) bool {
	_, ok := b.items[liftID]
	return ok
}

type LockoutState struct {
	LiftID string
	Reason string
	Active bool
	Since  time.Time
}

func (b *LockoutBoard) State(liftID string) LockoutState {
	item, ok := b.items[liftID]
	if !ok {
		return LockoutState{LiftID: liftID, Active: false}
	}
	return LockoutState{LiftID: item.LiftID, Reason: item.Reason, Active: item.Active, Since: item.Since}
}

func (b *LockoutBoard) ClearState(liftID string) LockoutState {
	state := b.State(liftID)
	if state.Active {
		delete(b.items, liftID)
	}
	return state
}

func (b *LockoutBoard) All() []Lockout {
	out := make([]Lockout, 0, len(b.items))
	for _, item := range b.items {
		out = append(out, item)
	}
	return out
}

func (b *LockoutBoard) Count() int {
	return len(b.items)
}

func (l *Lift) ApplyLockoutState(state LockoutState) error {
	if state.Active && state.LiftID != l.ID {
		return fmt.Errorf("lockout state belongs to %s not %s", state.LiftID, l.ID)
	}
	l.Lockout = state.Active
	l.Locked = state.Active
	l.Touch()
	return nil
}

func (l *Lift) ReleaseLockout(board *LockoutBoard) (LockoutState, error) {
	state := board.ClearState(l.ID)
	if !state.Active {
		return LockoutState{}, fmt.Errorf("lift %s has no active maintenance lockout", l.ID)
	}
	cleared := LockoutState{LiftID: l.ID, Active: false}
	if err := l.ApplyLockoutState(cleared); err != nil {
		return LockoutState{}, err
	}
	l.Moving = true
	l.Touch()
	return state, nil
}
