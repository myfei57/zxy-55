package store

func (s *Store) SaveMapping(trackID string, value any) error {
	return s.SaveJSON("mappings/"+trackID+".json", value)
}

func (s *Store) LoadMapping(trackID string, dst any) error {
	return s.LoadJSON("mappings/"+trackID+".json", dst)
}

func (s *Store) SaveMappingRevision(trackID string, value any) error {
	return s.SaveJSON("mapping-revisions/"+trackID+".json", value)
}

func (s *Store) LoadMappingRevision(trackID string, dst any) error {
	return s.LoadJSON("mapping-revisions/"+trackID+".json", dst)
}
