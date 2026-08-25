package ns

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Kind string

const (
	KindHoist Kind = "hoist"
	KindLift  Kind = "lift"
	KindLight Kind = "light"
	KindWagon Kind = "wagon"
)

type Entity struct {
	ID      string
	Kind    Kind
	Name    string
	ZoneID  string
	Created time.Time
	Updated time.Time
}

func NewEntity(kind Kind, name, zoneID string) Entity {
	now := time.Now().UTC()
	return Entity{
		ID:      uuid.NewString(),
		Kind:    kind,
		Name:    name,
		ZoneID:  zoneID,
		Created: now,
		Updated: now,
	}
}

func (e Entity) Touch() Entity {
	e.Updated = time.Now().UTC()
	return e
}

func (e Entity) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("ns: entity id is empty")
	}
	if e.Name == "" {
		return fmt.Errorf("ns: entity name is empty")
	}
	return nil
}
