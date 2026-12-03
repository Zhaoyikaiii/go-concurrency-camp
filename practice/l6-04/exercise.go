// L6-04 只用 channel 等待任务组
package exercise

type CountDown struct{}

func NewGroup(n int) *CountDown {
	panic("TODO: NewGroup")
}

func (g *CountDown) Done() {
	panic("TODO: Done")
}

func (g *CountDown) Wait() {
	panic("TODO: Wait")
}
