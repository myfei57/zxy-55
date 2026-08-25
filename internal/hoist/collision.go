package hoist

import "fmt"

type CollisionPair struct {
	Left  string
	Right string
}

type CollisionGuard struct {
	pairs []CollisionPair
}

func NewCollisionGuard(pairs ...CollisionPair) *CollisionGuard {
	return &CollisionGuard{pairs: pairs}
}

func (g *CollisionGuard) Add(pair CollisionPair) {
	g.pairs = append(g.pairs, pair)
}

func (g *CollisionGuard) Check(ids []string) error {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return fmt.Errorf("collision: duplicate hoist %s", id)
		}
		seen[id] = true
	}
	for _, pair := range g.pairs {
		if seen[pair.Left] && seen[pair.Right] {
			return fmt.Errorf("collision: hoists %s and %s cannot move together", pair.Left, pair.Right)
		}
	}
	return nil
}


func (g *CollisionGuard) Count() int {
	return len(g.pairs)
}
