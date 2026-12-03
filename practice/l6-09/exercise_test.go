package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestExactCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSpinSemaphore(2)
		check.True(t, s.TryAcquire() && s.TryAcquire() && !s.TryAcquire(), "许可不能透支")
		s.Release()
		s.Acquire()
		check.True(t, !s.TryAcquire(), "最后一份许可已被使用")
		s.Release()
		s.Release()
		var inside atomic.Int32
		check.Parallel(30, func(int) {
			s.Acquire()
			if inside.Add(1) > 2 {
				t.Error("同时进入者过多")
			}
			runtime.Gosched()
			inside.Add(-1)
			s.Release()
		})
	})
}
