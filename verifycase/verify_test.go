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

func TestScLiftLockoutCleared(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	lreg := lift.NewRegistry()
	l := lift.NewLift("lift1", "apron", "stage-b")
	if err := lreg.Add(l); err != nil {
		t.Fatal(err)
	}
	board := lift.NewLockoutBoard()
	lifts := lift.NewService(lreg, board, st)
	if err := lifts.SetMaintenanceLockout("lift1", "preventive"); err != nil {
		t.Fatal(err)
	}
	if !l.IsLocked() {
		t.Fatal("lockout not engaged")
	}
	hoists := hoist.NewService(hoist.NewRegistry(), st)
	sys := safety.NewSystem(hoists, lifts, audit.NewWriter(st), stage.NewStage("stage-1", "main", 18, 24, 12))
	if err := sys.ReleaseMaintenance("lift1", "done"); err != nil {
		t.Fatal(err)
	}
	if l.IsLocked() {
		t.Fatal("lockout still active after release")
	}
	if err := lifts.MoveTo("lift1", 3); err != nil {
		t.Fatalf("platform cannot move: %v", err)
	}
	board2 := lift.NewLockoutBoard()
	reg2 := lift.NewRegistry()
	l2 := lift.NewLift("lift1", "apron", "stage-b")
	if err := reg2.Add(l2); err != nil {
		t.Fatal(err)
	}
	lifts2 := lift.NewService(reg2, board2, st)
	if err := lifts2.Restore(); err != nil {
		t.Fatal(err)
	}
	if l2.IsLocked() {
		t.Fatal("lockout resurrected after restart")
	}
	if err := lifts2.MoveTo("lift1", 4); err != nil {
		t.Fatalf("platform cannot move after restart: %v", err)
	}
}
