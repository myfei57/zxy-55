package stage

import (
	"fmt"

	"stagectl/internal/track"
)

type Locator struct {
	mapping  track.Mapping
	revision track.MappingRevision
}

func NewLocator(mapping track.Mapping) *Locator {
	return &Locator{mapping: mapping}
}

func (l *Locator) Sync(mapping track.Mapping, revision track.MappingRevision) error {
	if revision.TrackID == "" {
		return fmt.Errorf("stage: mapping revision has no track id")
	}
	if mapping.Length != revision.Length {
		return fmt.Errorf("stage: mapping length %v does not match revision %v", mapping.Length, revision.Length)
	}
	l.mapping = mapping
	l.revision = revision
	return nil
}

func (l *Locator) Locate(position float64) track.ZoneRef {
	return l.mapping.ZoneFor(position)
}
