package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"stagectl/internal/audit"
	"stagectl/internal/console"
	"stagectl/internal/cue"
	"stagectl/internal/hoist"
	"stagectl/internal/lift"
	"stagectl/internal/light"
	"stagectl/internal/ns"
	"stagectl/internal/quota"
	"stagectl/internal/safety"
	"stagectl/internal/stage"
	"stagectl/internal/store"
	"stagectl/internal/track"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	st, err := store.Open(cfg.DataDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	deps := wire(st)
	for _, q := range []struct {
		id    string
		name  string
		limit int
	}{
		{"cue-run", "场景执行配额", 100},
		{"hoist-dispatch", "吊杆调度配额", 200},
		{"wagon-move", "台车移动配额", 50},
	} {
		if err := deps.Quota.Ensure(q.id, q.name, q.limit); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	if err := deps.Hoists.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Lifts.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Lights.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Cues.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Track.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Quota.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := deps.Audit.Restore(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, lt := range deps.Lights.All() {
		circuitID := "circ-" + lt.ID
		lt.CircuitID = circuitID
		deps.Lights.Update(lt)
		if err := deps.Lights.AddCircuit(light.Circuit{ID: circuitID, LightID: lt.ID, Powered: true}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	server := console.NewServer(deps)
	done := make(chan struct{})
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		_ = server.Shutdown()
		close(done)
	}()
	fmt.Printf("stagectl listening on %s root=%s\n", cfg.Addr, st.Root())
	if err := server.Listen(cfg.Addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	<-done
}

func wire(st *store.Store) console.Dependencies {
	zones := ns.NewZoneList(
		ns.NewZone("stage-a", "舞台前区", "amber"),
		ns.NewZone("stage-b", "舞台后区", "blue"),
		ns.NewZone("wing-left", "左侧台", "green"),
		ns.NewZone("wing-right", "右侧台", "red"),
	)
	entities := ns.NewRegistry()
	hoists := hoist.NewRegistry()
	for _, name := range []string{"幕布吊杆", "布景吊杆", "灯杆A", "灯杆B"} {
		e := ns.NewEntity(ns.KindHoist, name, "stage-a")
		_ = entities.Register(e)
		h := hoist.NewHoist(e.ID, name, e.ZoneID, 900)
		_ = hoists.Add(h)
	}
	lifts := lift.NewRegistry()
	for _, name := range []string{"主升降台", "侧台升降台"} {
		e := ns.NewEntity(ns.KindLift, name, "stage-b")
		_ = entities.Register(e)
		l := lift.NewLift(e.ID, name, e.ZoneID)
		_ = lifts.Add(l)
	}
	lights := light.NewRegistry()
	for _, name := range []string{"面光", "追光", "染色灯"} {
		e := ns.NewEntity(ns.KindLight, name, "stage-a")
		_ = entities.Register(e)
		lt := light.NewLight(e.ID, name, e.ZoneID)
		_ = lights.Add(lt)
	}
	wagons := track.NewRegistry()
	for _, name := range []string{"移动台车1", "移动台车2"} {
		e := ns.NewEntity(ns.KindWagon, name, "stage-b")
		_ = entities.Register(e)
		w := track.NewWagon(e.ID, name, "rail-1", e.ZoneID)
		_ = wagons.Add(w)
	}
	board := lift.NewLockoutBoard()
	guard := hoist.NewCollisionGuard(
		hoist.CollisionPair{Left: hoists.All()[2].ID, Right: hoists.All()[3].ID},
	)
	book := light.NewPresetBook()
	panel := light.NewCircuitPanel()
	cues := cue.NewRegistry()
	aw := audit.NewWriter(st)
	liftsvc := lift.NewService(lifts, board, st)
	lightsvc := light.NewService(lights, book, panel, st)
	quotasvc := quota.NewService(st)
	tracksvc := track.NewService(st, wagons)
	stageNow := stage.NewStage("stage-1", "主剧场", 18, 24, 12)
	scenery := stage.NewScenerySet()
	scenery.Add(stage.NewScenery("sc-1", "第一幕布景", 4))
	scenery.Add(stage.NewScenery("sc-2", "第二幕布景", 8))
	locator := stage.NewLocator(track.Mapping{})
	_ = tracksvc.AddTrack(track.NewTrack("rail-1", "主轨道", 20))
	_ = tracksvc.InstallMapping("rail-1", track.Mapping{
		Length: 20,
		Zones: []track.ZoneRef{
			{ID: "a", Name: "前区段", Start: 0, End: 10},
			{ID: "b", Name: "后区段", Start: 10, End: 20},
		},
	})
	mapping, _ := tracksvc.Mapping("rail-1")
	revision, _ := tracksvc.Revision("rail-1")
	_ = locator.Sync(mapping, revision)
	hoistsvc := hoist.NewService(hoists, st)
	cuesvc := cue.NewService(cues, hoistsvc, lightsvc, st, aw, guard, quotasvc)
	safetysvc := safety.NewSystem(hoistsvc, liftsvc, aw, stageNow)
	return console.Dependencies{
		Store:    st,
		Entities: entities,
		Zones:    zones,
		Hoists:   hoistsvc,
		Lifts:    liftsvc,
		Lights:   lightsvc,
		Cues:     cuesvc,
		Safety:   safetysvc,
		Track:    tracksvc,
		Quota:    quotasvc,
		Audit:    aw,
		Stage:    stageNow,
		Scenery:  scenery,
		Locator:  locator,
		Limits:   quota.DefaultLimits(),
	}
}
