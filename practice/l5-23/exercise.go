// L5-23 多把锁的获取次序
package exercise

type Scores struct{}

func NewScores(n int) *Scores {
	panic("TODO: NewScores")
}

func (s *Scores) Apply(ids []int) {
	panic("TODO: Apply")
}

func (s *Scores) Snapshot() []int {
	panic("TODO: Snapshot")
}
