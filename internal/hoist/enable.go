package hoist

import (
	"fmt"
	"time"
)

func (h *Hoist) SetEnabled(enabled bool) {
	h.Enabled = enabled
	h.Touch()
}

func (h *Hoist) IsEnabled() bool {
	return h.Enabled
}

type EnableReceipt struct {
	HoistID   string
	Enabled   bool
	Confirmed bool
	At        time.Time
}

func (h *Hoist) ApplyEnable(receipt EnableReceipt) error {
	if receipt.HoistID != h.ID {
		return fmt.Errorf("enable receipt belongs to %s not %s", receipt.HoistID, h.ID)
	}
	if !receipt.Confirmed {
		return fmt.Errorf("enable receipt for %s is not confirmed", h.ID)
	}
	h.Enabled = receipt.Enabled
	h.Touch()
	return nil
}
