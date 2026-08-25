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

type FadePolicy struct {
	MaxBrightnessSteps int
	MaxColorSteps      int
}

func DefaultFadePolicy() FadePolicy {
	return FadePolicy{MaxBrightnessSteps: 64, MaxColorSteps: 32}
}

func (p FadePolicy) Validate(steps []FadeStep) error {
	brightnessSeen := false
	brightnessCount := 0
	colorCount := 0
	for _, step := range steps {
		switch step.Kind {
		case FadeBrightness:
			if brightnessSeen {
				return fmt.Errorf("light: duplicate brightness step")
			}
			brightnessSeen = true
			brightnessCount++
			if step.Value < 0 || step.Value > 100 {
				return fmt.Errorf("light: brightness %d out of range", step.Value)
			}
		case FadeColor:
			if !brightnessSeen {
				return fmt.Errorf("light: color step precedes brightness step")
			}
			colorCount++
			if step.Value < 1000 || step.Value > 10000 {
				return fmt.Errorf("light: color temp %d out of range", step.Value)
			}
		default:
			return fmt.Errorf("light: unknown fade step %q", step.Kind)
		}
	}
	if brightnessCount > p.MaxBrightnessSteps || colorCount > p.MaxColorSteps {
		return fmt.Errorf("light: fade steps exceed policy limits")
	}
	return nil
}

func (s *Service) ExecuteFade(lightID string, steps []FadeStep) (*FadeRun, error) {
	if err := DefaultFadePolicy().Validate(steps); err != nil {
		return nil, err
	}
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
