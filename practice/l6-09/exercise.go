// L6-09 从自旋锁推广到计数信号量
package exercise

type SpinSemaphore struct{}

func NewSpinSemaphore(n int) *SpinSemaphore {
	panic("TODO: NewSpinSemaphore")
}

func (s *SpinSemaphore) TryAcquire() bool {
	panic("TODO: TryAcquire")
}

func (s *SpinSemaphore) Acquire() {
	panic("TODO: Acquire")
}

func (s *SpinSemaphore) Release() {
	panic("TODO: Release")
}
