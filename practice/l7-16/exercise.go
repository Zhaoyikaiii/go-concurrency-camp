// L7-16 合并短时间内不同键的请求
package exercise

import "time"

type Batcher struct{}

func NewBatcher(window time.Duration, fetch func([]string) map[string]int) *Batcher {
	panic("TODO: NewBatcher")
}

func (b *Batcher) Get(key string) int {
	panic("TODO: Get")
}

func (b *Batcher) Stop() {
	panic("TODO: Stop")
}
