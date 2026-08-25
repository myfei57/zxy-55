package safety

import (
	"time"

	"stagectl/internal/hoist"
)

func (s *System) ReleaseEStop() error {
	if err := s.RequireStageClear(); err != nil {
		return err
	}
	s.eStop = false
	for _, h := range s.hoists.All() {
		receipt := hoist.EnableReceipt{HoistID: h.ID, Enabled: true, Confirmed: true, At: time.Now().UTC()}
		if err := h.ApplyEnable(receipt); err != nil {
			return err
		}
		s.hoists.Update(h)
	}
	_, err := s.aw.Record("safety", "stage", "e-stop-release")
	return err
}
