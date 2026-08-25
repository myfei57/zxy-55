package store

func (s *Store) SavePosition(hoistID string, target float64) error {
	return s.SaveJSON("positions/"+hoistID+".json", map[string]float64{"target": target})
}

func (s *Store) LoadPosition(hoistID string) (float64, error) {
	var value map[string]float64
	if err := s.LoadJSON("positions/"+hoistID+".json", &value); err != nil {
		return 0, err
	}
	return value["target"], nil
}

func (s *Store) SavePositionReceipt(hoistID string, value any) error {
	return s.SaveJSON("position-receipts/"+hoistID+".json", value)
}

func (s *Store) LoadPositionReceipt(hoistID string, dst any) error {
	return s.LoadJSON("position-receipts/"+hoistID+".json", dst)
}
