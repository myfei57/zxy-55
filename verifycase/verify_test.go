package verifycase

import (
	"os"
	"path/filepath"
	"testing"

	"stagectl/internal/audit"
	"stagectl/internal/cue"
	"stagectl/internal/hoist"
	"stagectl/internal/light"
	"stagectl/internal/quota"
	"stagectl/internal/store"
)

func TestScCueAfterHoistPersist(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	hreg := hoist.NewRegistry()
	h := hoist.NewHoist("h1", "curtain", "stage-a", 800)
	if err := hreg.Add(h); err != nil {
		t.Fatal(err)
	}
	hoists := hoist.NewService(hreg, st)
	lights := light.NewService(light.NewRegistry(), light.NewPresetBook(), light.NewCircuitPanel(), st)
	creg := cue.NewRegistry()
	c := cue.NewCue("c1", "scene-1", 1)
	c.HoistMoves = []cue.HoistMove{{HoistID: "h1", Target: 5}}
	if err := creg.Add(c); err != nil {
		t.Fatal(err)
	}
	svc := cue.NewService(creg, hoists, lights, st, audit.NewWriter(st), hoist.NewCollisionGuard(), quota.NewService(st))
	blocked := filepath.Join(root, "positions")
	if err := os.WriteFile(blocked, []byte("block"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := svc.Run("c1"); err == nil {
		t.Fatal("expected persist failure")
	}
	if h.Position != 0 {
		t.Fatalf("hoist moved before durable: %v", h.Position)
	}
}
