package ns

type Zone struct {
	ID    string
	Name  string
	Color string
}

func NewZone(id, name, color string) Zone {
	return Zone{ID: id, Name: name, Color: color}
}

func (z Zone) Contains(entity Entity) bool {
	return entity.ZoneID == z.ID
}

type ZoneList struct {
	zones []Zone
}

func NewZoneList(zones ...Zone) *ZoneList {
	return &ZoneList{zones: zones}
}

func (l *ZoneList) Add(z Zone) {
	for i, existing := range l.zones {
		if existing.ID == z.ID {
			l.zones[i] = z
			return
		}
	}
	l.zones = append(l.zones, z)
}

func (l *ZoneList) Get(id string) (Zone, bool) {
	for _, z := range l.zones {
		if z.ID == id {
			return z, true
		}
	}
	return Zone{}, false
}

func (l *ZoneList) All() []Zone {
	return append([]Zone(nil), l.zones...)
}

func (l *ZoneList) Count() int {
	return len(l.zones)
}
