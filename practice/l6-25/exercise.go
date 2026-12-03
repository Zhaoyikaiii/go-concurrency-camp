// L6-25 公交到站时封闭本轮队列
package exercise

type Stop struct{}

func (s *Stop) Arrive(id int) {
	panic("TODO: Arrive")
}

func (s *Stop) Board(capacity int, board func(int)) {
	panic("TODO: Board")
}
