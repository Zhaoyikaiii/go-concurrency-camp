// L2-04 事件计数与独立快照
package exercise

type Stats struct{}

func (s *Stats) Inc(key string) {
	panic("TODO: Inc")
}

func (s *Stats) Snapshot() map[string]int {
	panic("TODO: Snapshot")
}
