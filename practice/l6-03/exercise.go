// L6-03 只用 channel 实现一次执行
package exercise

type Once struct{}

func NewOnce() *Once {
	panic("TODO: NewOnce")
}

func (o *Once) Do(f func()) {
	panic("TODO: Do")
}
