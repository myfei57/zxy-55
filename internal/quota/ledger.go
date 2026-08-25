package quota

import "time"

type LedgerEntry struct {
	ID      string
	QuotaID string
	Delta   int
	Reason  string
	At      time.Time
}

func NewLedgerEntry(quotaID string, delta int, reason string) LedgerEntry {
	return LedgerEntry{
		ID:      quotaID + "-" + time.Now().UTC().Format("20060102150405.000000000"),
		QuotaID: quotaID,
		Delta:   delta,
		Reason:  reason,
		At:      time.Now().UTC(),
	}
}

type Ledger struct {
	entries []LedgerEntry
}

func NewLedger() *Ledger {
	return &Ledger{}
}

func (l *Ledger) Append(entry LedgerEntry) {
	l.entries = append(l.entries, entry)
}

func (l *Ledger) Total(quotaID string) int {
	total := 0
	for _, entry := range l.entries {
		if entry.QuotaID == quotaID {
			total += entry.Delta
		}
	}
	return total
}

func (l *Ledger) Count() int {
	return len(l.entries)
}
