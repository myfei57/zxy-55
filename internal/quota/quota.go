package quota

import "fmt"

type Quota struct {
	ID    string
	Name  string
	Limit int
	Used  int
}

func NewQuota(id, name string, limit int) Quota {
	return Quota{ID: id, Name: name, Limit: limit}
}

func (q Quota) CanConsume(amount int) bool {
	return amount > 0 && q.Used+amount <= q.Limit
}

func (q *Quota) Consume(amount int) error {
	if !q.CanConsume(amount) {
		return fmt.Errorf("quota %s exhausted: %d/%d", q.ID, q.Used, q.Limit)
	}
	q.Used += amount
	return nil
}

func (q *Quota) Release(amount int) {
	q.Used -= amount
	if q.Used < 0 {
		q.Used = 0
	}
}

func (q Quota) UsedRatio() float64 {
	if q.Limit <= 0 {
		return 0
	}
	return float64(q.Used) / float64(q.Limit)
}
