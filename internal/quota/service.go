package quota

import (
	"fmt"
	"sort"

	"stagectl/internal/store"
)

type Service struct {
	st     *store.Store
	quotas map[string]Quota
	ledger *Ledger
}

func NewService(st *store.Store) *Service {
	return &Service{st: st, quotas: map[string]Quota{}, ledger: NewLedger()}
}

func (s *Service) Ensure(id, name string, limit int) error {
	if _, ok := s.quotas[id]; ok {
		return nil
	}
	q := NewQuota(id, name, limit)
	if err := s.st.SaveQuota(id, q); err != nil {
		return err
	}
	s.quotas[id] = q
	return nil
}

func (s *Service) Consume(id string, amount int, reason string) error {
	q, ok := s.quotas[id]
	if !ok {
		return fmt.Errorf("quota %s missing", id)
	}
	if err := q.Consume(amount); err != nil {
		return err
	}
	s.quotas[id] = q
	if err := s.st.SaveQuota(id, q); err != nil {
		return err
	}
	entry := NewLedgerEntry(id, amount, reason)
	s.ledger.Append(entry)
	return s.st.SaveLedger(entry.ID, entry)
}

func (s *Service) ConsumeIfExists(id string, amount int, reason string) error {
	if _, ok := s.quotas[id]; !ok {
		return nil
	}
	return s.Consume(id, amount, reason)
}

func (s *Service) Release(id string, amount int, reason string) error {
	q, ok := s.quotas[id]
	if !ok {
		return fmt.Errorf("quota %s missing", id)
	}
	q.Release(amount)
	s.quotas[id] = q
	if err := s.st.SaveQuota(id, q); err != nil {
		return err
	}
	entry := NewLedgerEntry(id, -amount, reason)
	s.ledger.Append(entry)
	return s.st.SaveLedger(entry.ID, entry)
}

func (s *Service) Snapshot(id string) (Quota, error) {
	q, ok := s.quotas[id]
	if !ok {
		return Quota{}, fmt.Errorf("quota %s missing", id)
	}
	return q, nil
}

func (s *Service) Reset(id string) error {
	q, ok := s.quotas[id]
	if !ok {
		return fmt.Errorf("quota %s missing", id)
	}
	q.Used = 0
	s.quotas[id] = q
	return s.st.SaveQuota(id, q)
}

func (s *Service) All() []Quota {
	out := make([]Quota, 0, len(s.quotas))
	for _, q := range s.quotas {
		out = append(out, q)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) LedgerCount() int {
	return s.ledger.Count()
}

func (s *Service) LedgerTotal(id string) int {
	return s.ledger.Total(id)
}

func (s *Service) Restore() error {
	ids, err := s.st.QuotaIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		var q Quota
		if err := s.st.LoadQuota(id, &q); err != nil {
			continue
		}
		s.quotas[id] = q
	}
	ledgerIDs, err := s.st.LedgerIDs()
	if err != nil {
		return err
	}
	for _, id := range ledgerIDs {
		var entry LedgerEntry
		if err := s.st.LoadJSON("ledger/"+id+".json", &entry); err != nil {
			continue
		}
		s.ledger.Append(entry)
	}
	return nil
}
