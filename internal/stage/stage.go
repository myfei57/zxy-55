package stage

type Stage struct {
	ID     string
	Name   string
	Width  float64
	Depth  float64
	Height float64
	Clear  bool
}

func NewStage(id, name string, width, depth, height float64) *Stage {
	return &Stage{ID: id, Name: name, Width: width, Depth: depth, Height: height}
}

func (s *Stage) SetClear(clear bool) {
	s.Clear = clear
}

func (s *Stage) Area() float64 {
	return s.Width * s.Depth
}

func (s *Stage) ValidHeight(position float64) bool {
	return position >= 0 && position <= s.Height
}
