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

func TestScLightFadeOrder(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lreg := light.NewRegistry()
	lt := light.NewLight("l1", "wash", "stage-a")
	lt.ColorTemp = 3200
	lt.Brightness = 20
	if err := lreg.Add(lt); err != nil {
		t.Fatal(err)
	}
	lights := light.NewService(lreg, light.NewPresetBook(), light.NewCircuitPanel(), st)
	creg := cue.NewRegistry()
	svc := cue.NewService(creg, hoist.NewService(hoist.NewRegistry(), st), lights, st, audit.NewWriter(st), hoist.NewCollisionGuard(), quota.NewService(st))
	run, err := svc.RunGradient(cue.Gradient{LightID: "l1", ToTemp: 5600, ToBright: 80})
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Events) < 2 {
		t.Fatal("missing fade events")
	}
	if run.Events[0] != "brightness:80" {
		t.Fatalf("fade switches color temp before brightness: %v", run.Events)
	}
}
