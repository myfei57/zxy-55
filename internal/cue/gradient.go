package cue

import "stagectl/internal/light"

type Gradient struct {
	LightID  string
	ToTemp   int
	ToBright int
}

func (s *Service) RunGradient(g Gradient) (*light.FadeRun, error) {
	steps := []light.FadeStep{
		{Kind: light.FadeColor, Value: g.ToTemp},
		{Kind: light.FadeBrightness, Value: g.ToBright},
	}
	return s.lights.ExecuteFade(g.LightID, steps)
}
