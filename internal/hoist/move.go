package hoist

import "fmt"

type MovePlan struct {
	HoistID string
	From    float64
	To      float64
	Steps   int
}

func (h *Hoist) PlanMove(to float64, steps int) MovePlan {
	return MovePlan{HoistID: h.ID, From: h.Position, To: to, Steps: steps}
}

func (h *Hoist) Step(plan MovePlan, step int) (float64, error) {
	if step < 0 || step > plan.Steps {
		return h.Position, fmt.Errorf("hoist %s invalid step %d", h.ID, step)
	}
	if plan.Steps == 0 {
		return plan.To, nil
	}
	ratio := float64(step) / float64(plan.Steps)
	return plan.From + (plan.To-plan.From)*ratio, nil
}
