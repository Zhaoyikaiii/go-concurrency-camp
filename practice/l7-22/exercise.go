// L7-22 并发连接池的借还
package exercise

import "context"

type Pool struct{}

func NewPool(capacity int) *Pool {
	panic("TODO: NewPool")
}

func (p *Pool) Borrow(ctx context.Context) (int, error) {
	panic("TODO: Borrow")
}

func (p *Pool) Release(id int) {
	panic("TODO: Release")
}

func (p *Pool) Close() {
	panic("TODO: Close")
}
