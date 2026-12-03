// L4-18 限制同时在途的任务
package exercise

import "context"

type Semaphore struct{}

func NewSemaphore(capacity int) *Semaphore {
	panic("TODO: NewSemaphore")
}

func (s *Semaphore) Acquire(ctx context.Context) error {
	panic("TODO: Acquire")
}

func (s *Semaphore) Release() {
	panic("TODO: Release")
}
