package lift

import "time"

type Lift struct {
	ID      string
	Name    string
	ZoneID  string
	Level   float64
	Locked  bool
	Lockout bool
	Moving  bool
	Updated time.Time
}

func NewLift(id, name, zoneID string) *Lift {
	return &Lift{
		ID:      id,
		Name:    name,
		ZoneID:  zoneID,
		Locked:  true,
		Updated: time.Now().UTC(),
	}
}

func (l *Lift) IsLocked() bool {
	return l.Locked || l.Lockout
}

func (l *Lift) Touch() {
	l.Updated = time.Now().UTC()
}
