package store

import "strings"

func (s *Store) SaveAudit(recordID string, value any) error {
	return s.SaveJSON("audit/"+recordID+".json", value)
}

func (s *Store) AuditIDs() ([]string, error) {
	names, err := s.List("audit")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}
