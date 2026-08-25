package light

import "fmt"

type Circuit struct {
	ID      string
	LightID string
	Powered bool
}

type CircuitPanel struct {
	items map[string]Circuit
}

func NewCircuitPanel() *CircuitPanel {
	return &CircuitPanel{items: map[string]Circuit{}}
}

func (p *CircuitPanel) Add(c Circuit) {
	p.items[c.ID] = c
}

func (p *CircuitPanel) Power(circuitID string, on bool) error {
	c, ok := p.items[circuitID]
	if !ok {
		return fmt.Errorf("light: circuit %s missing", circuitID)
	}
	c.Powered = on
	p.items[circuitID] = c
	return nil
}

func (p *CircuitPanel) Powered(circuitID string) bool {
	return p.items[circuitID].Powered
}

func (p *CircuitPanel) Count() int {
	return len(p.items)
}
