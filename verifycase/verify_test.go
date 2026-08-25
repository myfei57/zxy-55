package verifycase

import (
	"testing"

	"stagectl/internal/stage"
	"stagectl/internal/store"
	"stagectl/internal/track"
)

func TestScTrackMappingFresh(t *testing.T) {
	root := t.TempDir()
	st, err := store.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	svc := track.NewService(st, track.NewRegistry())
	if err := svc.AddTrack(track.NewTrack("rail-1", "main", 20)); err != nil {
		t.Fatal(err)
	}
	old := track.Mapping{Length: 20, Zones: []track.ZoneRef{
		{ID: "a", Name: "A", Start: 0, End: 10},
		{ID: "b", Name: "B", Start: 10, End: 20},
	}}
	if err := svc.InstallMapping("rail-1", old); err != nil {
		t.Fatal(err)
	}
	newZones := []track.ZoneRef{
		{ID: "a", Name: "A", Start: 0, End: 10},
		{ID: "b", Name: "B", Start: 10, End: 20},
		{ID: "c", Name: "C", Start: 20, End: 30},
	}
	if err := svc.ExtendRail("rail-1", 30, newZones); err != nil {
		t.Fatal(err)
	}
	mapping, err := svc.Mapping("rail-1")
	if err != nil {
		t.Fatal(err)
	}
	locator := stage.NewLocator(mapping)
	zone := locator.Locate(25)
	if zone.ID != "c" {
		t.Fatalf("wagon located in stale zone %q", zone.ID)
	}
}
