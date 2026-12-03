package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestTryAndContend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var l SpinLock
		check.True(t, l.TryLock() && !l.TryLock(), "第二次尝试应立即失败")
		l.Unlock()
		var value int
		check.Parallel(50, func(int) {
			l.Lock()
			value++
			l.Unlock()
		})
		check.Equal(t, value, 50)
	})
}
