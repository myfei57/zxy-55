package verifycase

import (
	"testing"

	"stagectl/internal/audit"
	"stagectl/internal/cue"
	"stagectl/internal/hoist"
	"stagectl/internal/light"
	"stagectl/internal/quota"
	"stagectl/internal/store"
)

func TestScNoCueReplayAfterReset(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	hreg := hoist.NewRegistry()
	h := hoist.NewHoist("h1", "curtain", "zone-a", 800)
	if err := hreg.Add(h); err != nil {
		t.Fatal(err)
	}
	hoists := hoist.NewService(hreg, st)
	lights := light.NewService(light.NewRegistry(), light.NewPresetBook(), light.NewCircuitPanel(), st)
	creg := cue.NewRegistry()
	c := cue.NewCue("c1", "rehearsal-final", 9)
	c.HoistMoves = []cue.HoistMove{{HoistID: "h1", Target: 6}}
	if err := creg.Add(c); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveCue("c1", c); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveLastCue("c1"); err != nil {
		t.Fatal(err)
	}
	svc := cue.NewService(creg, hoists, lights, st, audit.NewWriter(st), hoist.NewCollisionGuard(), quota.NewService(st))
	if err := svc.Reset(); err != nil {
		t.Fatal(err)
	}
	if h.Position != 0 {
		t.Fatalf("reset replayed last cue: %v", h.Position)
	}
	if _, err := st.LastCueID(); err == nil {
		t.Fatal("last cue marker not cleared")
	}
}
