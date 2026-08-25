package cue

import (
	"fmt"

	"stagectl/internal/light"
)

type Gradient struct {
	LightID  string
	ToTemp   int
	ToBright int
}

func buildFadeSteps(g Gradient) ([]light.FadeStep, error) {
	if g.ToBright < 0 || g.ToBright > 100 {
		return nil, fmt.Errorf("cue: brightness %d out of range", g.ToBright)
	}
	if g.ToTemp < 1000 || g.ToTemp > 10000 {
		return nil, fmt.Errorf("cue: color temp %d out of range", g.ToTemp)
	}
	return []light.FadeStep{
		{Kind: light.FadeBrightness, Value: g.ToBright},
		{Kind: light.FadeColor, Value: g.ToTemp},
	}, nil
}

func (s *Service) RunGradient(g Gradient) (*light.FadeRun, error) {
	steps, err := buildFadeSteps(g)
	if err != nil {
		return nil, err
	}
	return s.lights.ExecuteFade(g.LightID, steps)
}
