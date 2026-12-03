package exercise

import (
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPairsOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := NewDance()
		var finished atomic.Int32
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() {
				d.Match(0)
				finished.Add(1)
			})
		}
		synctest.Wait()
		check.Equal(t, finished.Load(), int32(0))
		d.Match(1)
		d.Match(1)
		synctest.Wait()
		check.Equal(t, finished.Load(), int32(2))
		d.Match(1)
		wg.Wait()
	})
}
