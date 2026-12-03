// L7-17 过载的 HTTP 工作队列
package exercise

type Queue struct{}

func NewQueue(workers, waiting int) *Queue {
	panic("TODO: NewQueue")
}

func (q *Queue) TrySubmit(job func()) bool {
	panic("TODO: TrySubmit")
}

func (q *Queue) Stop() {
	panic("TODO: Stop")
}
