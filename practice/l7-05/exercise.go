// L7-05 空闲连接的清理
package exercise

import "time"

type IdleSet struct{}

func (s *IdleSet) Touch(name string, now time.Time) {
	panic("TODO: Touch")
}

func (s *IdleSet) Expire(now time.Time, ttl time.Duration) []string {
	panic("TODO: Expire")
}
