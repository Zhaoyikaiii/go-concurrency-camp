package exercise

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneCook(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		p := NewPot(4, func() {
			calls.Add(1)
			runtime.Gosched()
		})
		check.Parallel(17, func(int) { p.Take() })
		check.Equal(t, calls.Load(), int32(5))
	})
}
