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

func TestScSafetyInterlockOrder(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lreg := lift.NewRegistry()
	l := lift.NewLift("lift2", "side-stage", "zone-b")
	l.Locked = false
	if err := lreg.Add(l); err != nil {
		t.Fatal(err)
	}
	board := lift.NewLockoutBoard()
	lifts := lift.NewService(lreg, board, st)
	hoists := hoist.NewService(hoist.NewRegistry(), st)
	sys := safety.NewSystem(hoists, lifts, audit.NewWriter(st), stage.NewStage("stage-1", "main", 18, 24, 12))
	sys.AddZone("zone-b")
	if err := sys.InterlockRelease("lift2", "zone-b"); err == nil {
		t.Fatal("expected zone confirm error")
	}
	if l.Moving {
		t.Fatalf("lift released before zone confirmed: moving=%v", l.Moving)
	}
}
