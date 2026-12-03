// L7-13 并发会话的过期清理
package exercise

import "time"

type Sessions struct{}

func (s *Sessions) Touch(id string, now time.Time) {
	panic("TODO: Touch")
}

func (s *Sessions) Sweep(now time.Time, ttl time.Duration) int {
	panic("TODO: Sweep")
}

func (s *Sessions) Has(id string) bool {
	panic("TODO: Has")
}
