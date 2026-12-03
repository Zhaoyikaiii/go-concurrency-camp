// L5-14 配置快照的原子替换
package exercise

type Snapshot struct{ A, B int }

type Store struct{}

func (s *Store) Publish(v Snapshot) {
	panic("TODO: Publish")
}

func (s *Store) Load() Snapshot {
	panic("TODO: Load")
}
