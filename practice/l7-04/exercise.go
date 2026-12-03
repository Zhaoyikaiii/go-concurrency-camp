// L7-04 慢订阅者的消息策略
package exercise

type Broker struct{}

func (b *Broker) Subscribe(capacity int) (<-chan string, func()) {
	panic("TODO: Subscribe")
}

func (b *Broker) Publish(message string) {
	panic("TODO: Publish")
}
