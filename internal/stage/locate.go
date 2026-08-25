package stage

import "stagectl/internal/track"

type Locator struct {
	mapping track.Mapping
}

func NewLocator(mapping track.Mapping) *Locator {
	return &Locator{mapping: mapping}
}

func (l *Locator) Locate(position float64) track.ZoneRef {
	return l.mapping.ZoneFor(position)
}
