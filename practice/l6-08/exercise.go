// L6-08 用原子指令做自旋锁与 TryLock
package exercise

type SpinLock struct{}

func (l *SpinLock) Lock() {
	panic("TODO: Lock")
}

func (l *SpinLock) TryLock() bool {
	panic("TODO: TryLock")
}

func (l *SpinLock) Unlock() {
	panic("TODO: Unlock")
}
