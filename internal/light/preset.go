package light

import (
	"fmt"
	"time"
)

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
	items     map[string]Preset
	order     []string
	revisions map[string]int
}

func NewPresetBook() *PresetBook {
	return &PresetBook{items: map[string]Preset{}, revisions: map[string]int{}}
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

func (b *PresetBook) NextRevision(presetID string) int {
	b.revisions[presetID]++
	return b.revisions[presetID]
}

func (b *PresetBook) RestoreRevision(presetID string, revision int) {
	if revision > b.revisions[presetID] {
		b.revisions[presetID] = revision
	}
}

type PresetRevision struct {
	LightID   string
	PresetID  string
	Revision  int
	AppliedAt time.Time
}

func (s *Service) RefreshPreset(lightID string) (PresetRevision, error) {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return PresetRevision{}, err
	}
	preset, ok := s.book.Get(lt.PresetID)
	if !ok {
		return PresetRevision{}, fmt.Errorf("light %s preset %s missing", lightID, lt.PresetID)
	}
	revision := s.book.NextRevision(lt.PresetID)
	rev := PresetRevision{
		LightID:   lightID,
		PresetID:  preset.ID,
		Revision:  revision,
		AppliedAt: time.Now().UTC(),
	}
	if err := s.ApplyPreset(lightID, preset); err != nil {
		return PresetRevision{}, err
	}
	if err := s.st.SaveLightPresetRevision(lightID, rev); err != nil {
		return PresetRevision{}, err
	}
	return rev, nil
}

func (s *Service) UpdatePreset(lightID string, preset Preset) error {
	lt, err := s.reg.Get(lightID)
	if err != nil {
		return err
	}
	if err := s.book.Save(preset); err != nil {
		return err
	}
	if err := s.st.SavePreset(preset.ID, preset); err != nil {
		return err
	}
	lt.PresetID = preset.ID
	if err := s.st.SaveLightPreset(lightID, preset.ID); err != nil {
		return err
	}
	_, err = s.RefreshPreset(lightID)
	return err
}
