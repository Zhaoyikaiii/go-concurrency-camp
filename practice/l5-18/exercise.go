// L5-18 不同大小的缓冲区共用 sync.Pool
package exercise

import "bytes"

type BufferPool struct{}

func NewPool(max int) *BufferPool {
	panic("TODO: NewPool")
}

func (p *BufferPool) Get() *bytes.Buffer {
	panic("TODO: Get")
}

func (p *BufferPool) Put(b *bytes.Buffer) bool {
	panic("TODO: Put")
}
