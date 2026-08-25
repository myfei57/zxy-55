package hoist

func (h *Hoist) SetEnabled(enabled bool) {
	h.Enabled = enabled
	h.Touch()
}

func (h *Hoist) IsEnabled() bool {
	return h.Enabled
}

