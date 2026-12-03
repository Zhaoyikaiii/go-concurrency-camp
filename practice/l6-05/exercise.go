// L6-05 给 channel 建一个条件变量模型
package exercise

type Channel struct{}

func NewChannel(capacity int) *Channel {
	panic("TODO: NewChannel")
}

func (c *Channel) Send(v int) {
	panic("TODO: Send")
}

func (c *Channel) Receive() int {
	panic("TODO: Receive")
}
