package audit

import (
	"time"

	"github.com/google/uuid"
)

type Record struct {
	ID      string
	At      time.Time
	Source  string
	Subject string
	Action  string
}

func NewRecord(source, subject, action string) Record {
	return Record{
		ID:      uuid.NewString(),
		At:      time.Now().UTC(),
		Source:  source,
		Subject: subject,
		Action:  action,
	}
}
