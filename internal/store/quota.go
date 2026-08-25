package store

import "strings"

func (s *Store) SaveQuota(quotaID string, value any) error {
	return s.SaveJSON("quotas/"+quotaID+".json", value)
}

func (s *Store) LoadQuota(quotaID string, dst any) error {
	return s.LoadJSON("quotas/"+quotaID+".json", dst)
}

func (s *Store) QuotaIDs() ([]string, error) {
	names, err := s.List("quotas")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}

func (s *Store) SaveLedger(entryID string, value any) error {
	return s.SaveJSON("ledger/"+entryID+".json", value)
}

func (s *Store) LedgerIDs() ([]string, error) {
	names, err := s.List("ledger")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, strings.TrimSuffix(name, ".json"))
	}
	return out, nil
}
