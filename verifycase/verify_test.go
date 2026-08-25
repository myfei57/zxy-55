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

func TestScHoistOverloadLatchReset(t *testing.T) {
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
	if err := hoists.TripOverload("h1", "rope"); err != nil {
		t.Fatal(err)
	}
	if !h.IsOverloaded() {
		t.Fatal("overload not tripped")
	}
	if err := sys.ResetOverload("h1", "operator"); err != nil {
		t.Fatal(err)
	}
	if h.IsOverloaded() {
		t.Fatal("overload latch still set after reset")
	}
	if err := h.Seek(4); err != nil {
		t.Fatalf("hoist stuck after reset: %v", err)
	}
}
