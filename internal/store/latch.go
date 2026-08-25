package store

func (s *Store) SaveLatch(hoistID string, latched bool) error {
	return s.SaveJSON("latches/"+hoistID+".json", map[string]bool{"latched": latched})
}

func (s *Store) LoadLatch(hoistID string) (bool, error) {
	var value map[string]bool
	if err := s.LoadJSON("latches/"+hoistID+".json", &value); err != nil {
		return false, err
	}
	return value["latched"], nil
}
