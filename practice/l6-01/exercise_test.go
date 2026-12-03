package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestGenerations(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBarrier(3)
		var arrived [50]atomic.Int32
		check.Parallel(3, func(int) {
			for i := range arrived {
				arrived[i].Add(1)
				b.Wait()
				if arrived[i].Load() != 3 {
					t.Errorf("第 %d 轮提前放行", i)
					return
				}
			}
		})
		NewBarrier(1).Wait()
	})
}
