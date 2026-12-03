// L1-09 三个回调按序执行
package exercise

type Order struct{}

func NewOrder() *Order {
	panic("TODO: NewOrder")
}

func (o *Order) Step(index int, run func()) {
	panic("TODO: Step")
}
