package store

import "strings"

func (s *Store) SavePreset(presetID string, value any) error {
	return s.SaveJSON("presets/"+presetID+".json", value)
}

func (s *Store) LoadPreset(presetID string, dst any) error {
	return s.LoadJSON("presets/"+presetID+".json", dst)
}

func (s *Store) SaveLightPreset(lightID, presetID string) error {
	return s.SaveJSON("light-presets/"+lightID+".json", map[string]string{"preset_id": presetID})
}

func (s *Store) LoadLightPreset(lightID string) (string, error) {
	var value map[string]string
	if err := s.LoadJSON("light-presets/"+lightID+".json", &value); err != nil {
		return "", err
	}
	return value["preset_id"], nil
}

func (s *Store) PresetIDs() ([]string, error) {
	names, err := s.List("presets")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}

func (s *Store) SaveLightPresetRevision(lightID string, value any) error {
	return s.SaveJSON("light-preset-revisions/"+lightID+".json", value)
}

func (s *Store) LoadLightPresetRevision(lightID string, dst any) error {
	return s.LoadJSON("light-preset-revisions/"+lightID+".json", dst)
}
