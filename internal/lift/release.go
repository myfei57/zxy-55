package lift

import "fmt"

func (l *Lift) Release() error {
	if l.IsLocked() {
		return fmt.Errorf("lift %s is locked", l.ID)
	}
	l.Moving = true
	l.Touch()
	return nil
}

