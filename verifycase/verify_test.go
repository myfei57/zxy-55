package verifycase

import (
	"testing"

	"stagectl/internal/audit"
	"stagectl/internal/hoist"
	"stagectl/internal/lift"
	"stagectl/internal/safety"
	"stagectl/internal/stage"
	"stagectl/internal/store"
)

func TestScEStopReleaseOrder(t *testing.T) {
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
	lifts := lift.NewService(lift.NewRegistry(), lift.NewLockoutBoard(), st)
	sys := safety.NewSystem(hoists, lifts, audit.NewWriter(st), stage.NewStage("stage-1", "main", 18, 24, 12))
	if err := sys.SetEStop(true); err != nil {
		t.Fatal(err)
	}
	if h.IsEnabled() {
		t.Fatal("hoist still enabled after e-stop")
	}
	if err := sys.ReleaseEStop(); err == nil {
		t.Fatal("expected stage clear error")
	}
	if h.IsEnabled() {
		t.Fatal("hoist re-enabled before stage confirmed clear")
	}
}
