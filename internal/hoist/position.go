package hoist

import "fmt"

func (h *Hoist) Seek(target float64) error {
	if !h.Enabled {
		return fmt.Errorf("hoist %s disabled", h.ID)
	}
	if h.Overload {
		return fmt.Errorf("hoist %s overloaded", h.ID)
	}
	if target < 0 {
		return fmt.Errorf("hoist %s target below zero", h.ID)
	}
	h.Position = target
	h.Target = target
	h.Touch()
	return nil
}
