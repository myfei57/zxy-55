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

func TestScLightPresetFresh(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lreg := light.NewRegistry()
	lt := light.NewLight("l1", "follow", "stage-a")
	if err := lreg.Add(lt); err != nil {
		t.Fatal(err)
	}
	book := light.NewPresetBook()
	lights := light.NewService(lreg, book, light.NewCircuitPanel(), st)
	pA := light.NewPreset("pa", "low", 30, 3200, -10, 5)
	pB := light.NewPreset("pb", "high", 90, 5600, 12, -3)
	if err := lights.SavePreset(pA); err != nil {
		t.Fatal(err)
	}
	if err := lights.SavePreset(pB); err != nil {
		t.Fatal(err)
	}
	lt.PresetID = "pa"
	lreg.Update(lt)
	if err := lights.UpdatePreset("l1", pB); err != nil {
		t.Fatal(err)
	}
	creg := cue.NewRegistry()
	svc := cue.NewService(creg, hoist.NewService(hoist.NewRegistry(), st), lights, st, audit.NewWriter(st), hoist.NewCollisionGuard(), quota.NewService(st))
	if err := svc.FollowSpot("l1"); err != nil {
		t.Fatal(err)
	}
	out := lt.Output()
	if out.Pan != 12 || out.Tilt != -3 {
		t.Fatalf("follow spot uses stale preset: %v", out)
	}
}
