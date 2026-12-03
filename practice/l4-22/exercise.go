// L4-22 按键限流
package exercise

import "time"

type Limiter struct{}

func NewLimiter(window time.Duration) *Limiter {
	panic("TODO: NewLimiter")
}

func (l *Limiter) Allow(key string, now time.Time) bool {
	panic("TODO: Allow")
}
