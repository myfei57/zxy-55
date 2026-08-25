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

func TestScHoistCollisionOrder(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	hreg := hoist.NewRegistry()
	h1 := hoist.NewHoist("h1", "batten-a", "zone-a", 500)
	h2 := hoist.NewHoist("h2", "batten-b", "zone-a", 500)
	if err := hreg.Add(h1); err != nil {
		t.Fatal(err)
	}
	if err := hreg.Add(h2); err != nil {
		t.Fatal(err)
	}
	hoists := hoist.NewService(hreg, st)
	guard := hoist.NewCollisionGuard(hoist.CollisionPair{Left: "h1", Right: "h2"})
	creg := cue.NewRegistry()
	svc := cue.NewService(creg, hoists, light.NewService(light.NewRegistry(), light.NewPresetBook(), light.NewCircuitPanel(), st), st, audit.NewWriter(st), guard, quota.NewService(st))
	targets := map[string]float64{"h1": 8, "h2": 9}
	if err := svc.Dispatch([]string{"h1", "h2"}, targets); err == nil {
		t.Fatal("expected collision error")
	}
	if h1.Position != 0 || h2.Position != 0 {
		t.Fatalf("hoists moved before collision check: %v %v", h1.Position, h2.Position)
	}
}
