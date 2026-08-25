package audit

func (w *Writer) Query(source, subject string) []Record {
	out := make([]Record, 0, len(w.records))
	for _, record := range w.records {
		if source != "" && record.Source != source {
			continue
		}
		if subject != "" && record.Subject != subject {
			continue
		}
		out = append(out, record)
	}
	return out
}
