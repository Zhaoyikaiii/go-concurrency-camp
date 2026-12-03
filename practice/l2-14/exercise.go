// L2-14 可关闭的 FIFO 队列
package exercise

type Queue struct{}

func NewQueue() *Queue {
	panic("TODO: NewQueue")
}

func (q *Queue) Push(v int) bool {
	panic("TODO: Push")
}

func (q *Queue) Pop() (int, bool) {
	panic("TODO: Pop")
}

func (q *Queue) Close() {
	panic("TODO: Close")
}
