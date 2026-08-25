package lift

import "time"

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

func (b *LockoutBoard) Clear(liftID string) {
	delete(b.items, liftID)
}

func (b *LockoutBoard) IsLocked(liftID string) bool {
	_, ok := b.items[liftID]
	return ok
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
