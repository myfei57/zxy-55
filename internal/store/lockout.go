package store

import "strings"

func (s *Store) SaveLockout(liftID, reason string) error {
	return s.SaveJSON("lockouts/"+liftID+".json", map[string]string{"reason": reason})
}

func (s *Store) LoadLockout(liftID string) (string, error) {
	var value map[string]string
	if err := s.LoadJSON("lockouts/"+liftID+".json", &value); err != nil {
		return "", err
	}
	return value["reason"], nil
}

func (s *Store) ClearLockout(liftID string) error {
	return s.Remove("lockouts/" + liftID + ".json")
}

func (s *Store) LockoutIDs() ([]string, error) {
	names, err := s.List("lockouts")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}
