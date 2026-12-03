// L4-19 按任务权重分配许可
package exercise

type Weighted struct{}

func NewWeighted(capacity int) *Weighted {
	panic("TODO: NewWeighted")
}

func (s *Weighted) Acquire(n int) {
	panic("TODO: Acquire")
}

func (s *Weighted) Release(n int) {
	panic("TODO: Release")
}
