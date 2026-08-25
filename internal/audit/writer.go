package audit

import "stagectl/internal/store"

type Writer struct {
	st      *store.Store
	records []Record
}

func NewWriter(st *store.Store) *Writer {
	return &Writer{st: st, records: []Record{}}
}

func (w *Writer) Record(source, subject, action string) (Record, error) {
	record := NewRecord(source, subject, action)
	if err := w.st.SaveAudit(record.ID, record); err != nil {
		return Record{}, err
	}
	w.records = append(w.records, record)
	return record, nil
}

func (w *Writer) All() []Record {
	return append([]Record(nil), w.records...)
}

func (w *Writer) Count() int {
	return len(w.records)
}

func (w *Writer) Restore() error {
	ids, err := w.st.AuditIDs()
	if err != nil {
		return err
	}
	for _, id := range ids {
		var record Record
		if err := w.st.LoadJSON("audit/"+id+".json", &record); err != nil {
			continue
		}
		w.records = append(w.records, record)
	}
	return nil
}
