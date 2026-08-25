package lift

import "fmt"

func (l *Lift) MoveTo(level float64) error {
	if l.IsLocked() {
		return fmt.Errorf("lift %s is locked", l.ID)
	}
	l.Level = level
	l.Moving = true
	l.Touch()
	return nil
}
