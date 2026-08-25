package light

import "fmt"

type FadeKind string

const (
	FadeColor      FadeKind = "color"
	FadeBrightness FadeKind = "brightness"
)

type FadeStep struct {
	Kind  FadeKind
	Value int
}

type FadeRun struct {
	LightID  string
	ToTemp   int
	ToBright int
	Events   []string
}

func (s *Service) ExecuteFade(lightID string, steps []FadeStep) (*FadeRun, error) {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return nil, err
	}
	run := &FadeRun{LightID: lightID}
	for _, step := range steps {
		switch step.Kind {
		case FadeColor:
			run.Events = append(run.Events, fmt.Sprintf("color:%d", step.Value))
			lt.ColorTemp = step.Value
			run.ToTemp = step.Value
		case FadeBrightness:
			run.Events = append(run.Events, fmt.Sprintf("brightness:%d", step.Value))
			lt.Brightness = step.Value
			run.ToBright = step.Value
		default:
			return nil, fmt.Errorf("light: unknown fade step %q", step.Kind)
		}
	}
	lt.FadeActive = true
	lt.Touch()
	s.reg.Update(lt)
	return run, nil
}
