package hoist

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"stagectl/internal/store"
)

type PositionReceipt struct {
	HoistID string
	Target  float64
	Nonce   string
}

func NewPositionReceipt(hoistID string, target float64) PositionReceipt {
	return PositionReceipt{HoistID: hoistID, Target: target, Nonce: randomNonce()}
}

func randomNonce() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func (r PositionReceipt) Validate(h *Hoist) error {
	if r.HoistID != h.ID {
		return fmt.Errorf("position receipt belongs to %s not %s", r.HoistID, h.ID)
	}
	if r.Target < 0 {
		return fmt.Errorf("position receipt target below zero")
	}
	if r.Nonce == "" {
		return fmt.Errorf("position receipt has empty nonce")
	}
	return nil
}

func (h *Hoist) SetTarget(target float64) error {
	if !h.Enabled {
		return fmt.Errorf("hoist %s disabled", h.ID)
	}
	if h.Overload {
		return fmt.Errorf("hoist %s overloaded", h.ID)
	}
	if target < 0 {
		return fmt.Errorf("hoist %s target below zero", h.ID)
	}
	h.Target = target
	h.Touch()
	return nil
}

func (h *Hoist) SeekDurable(st *store.Store, receipt PositionReceipt) error {
	if err := h.SetTarget(receipt.Target); err != nil {
		return err
	}
	if err := st.SavePosition(h.ID, receipt.Target); err != nil {
		return err
	}
	if err := st.SavePositionReceipt(h.ID, receipt); err != nil {
		return err
	}
	if err := receipt.Validate(h); err != nil {
		return err
	}
	h.Position = receipt.Target
	h.Touch()
	return nil
}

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
