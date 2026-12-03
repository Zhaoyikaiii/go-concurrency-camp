// L4-24 允许等待或立即拒绝的缓冲
package exercise

import "context"

type Buffer struct{}

func NewBuffer(capacity int) *Buffer {
	panic("TODO: NewBuffer")
}

func (b *Buffer) TryPut(v int) bool {
	panic("TODO: TryPut")
}

func (b *Buffer) Put(ctx context.Context, v int) error {
	panic("TODO: Put")
}

func (b *Buffer) Get(ctx context.Context) (int, error) {
	panic("TODO: Get")
}
