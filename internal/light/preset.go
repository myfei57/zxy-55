package light

import "fmt"

type Preset struct {
	ID         string
	Name       string
	Brightness int
	ColorTemp  int
	Pan        float64
	Tilt       float64
}

func NewPreset(id, name string, brightness, colorTemp int, pan, tilt float64) Preset {
	return Preset{
		ID:         id,
		Name:       name,
		Brightness: brightness,
		ColorTemp:  colorTemp,
		Pan:        pan,
		Tilt:       tilt,
	}
}

type PresetBook struct {
	items map[string]Preset
	order []string
}

func NewPresetBook() *PresetBook {
	return &PresetBook{items: map[string]Preset{}}
}

func (b *PresetBook) Save(p Preset) error {
	if p.ID == "" {
		return fmt.Errorf("light: preset id is empty")
	}
	if _, exists := b.items[p.ID]; !exists {
		b.order = append(b.order, p.ID)
	}
	b.items[p.ID] = p
	return nil
}

func (b *PresetBook) Get(id string) (Preset, bool) {
	p, ok := b.items[id]
	return p, ok
}

func (b *PresetBook) Count() int {
	return len(b.items)
}

func (b *PresetBook) IDs() []string {
	return append([]string(nil), b.order...)
}

func (s *Service) UpdatePreset(lightID string, preset Preset) error {
	if _, err := s.reg.Get(lightID); err != nil {
		return err
	}
	if err := s.book.Save(preset); err != nil {
		return err
	}
	if err := s.st.SavePreset(preset.ID, preset); err != nil {
		return err
	}
	// 预置位调整后必须立即把新值刷新到灯具，否则追光仍按旧预置位投射，
	// 主角会落在光区外、录像发暗。ApplyPreset 会同步 Pan/Tilt/Brightness
	// 并 Touch 落库。
	return s.ApplyPreset(lightID, preset)
}
