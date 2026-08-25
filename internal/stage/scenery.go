package stage

import "math"

type Scenery struct {
	ID    string
	Name  string
	Level float64
}

func NewScenery(id, name string, level float64) Scenery {
	return Scenery{ID: id, Name: name, Level: level}
}

type ScenerySet struct {
	items []Scenery
}

func NewScenerySet() *ScenerySet {
	return &ScenerySet{}
}

func (s *ScenerySet) Add(item Scenery) {
	s.items = append(s.items, item)
}

func (s *ScenerySet) Nearest(level float64) (Scenery, float64) {
	best := Scenery{}
	distance := math.MaxFloat64
	for _, item := range s.items {
		d := math.Abs(item.Level - level)
		if d < distance {
			distance = d
			best = item
		}
	}
	return best, distance
}

func (s *ScenerySet) Count() int {
	return len(s.items)
}

func (s *ScenerySet) All() []Scenery {
	return append([]Scenery(nil), s.items...)
}
