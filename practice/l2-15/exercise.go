// L2-15 有容量上限的阻塞队列
package exercise

type Bounded struct{}

func NewBounded(capacity int) *Bounded {
	panic("TODO: NewBounded")
}

func (q *Bounded) Put(v int) {
	panic("TODO: Put")
}

func (q *Bounded) Get() int {
	panic("TODO: Get")
}
