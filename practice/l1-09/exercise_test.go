package exercise

import (
	"sync"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestEveryArrivalOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
			o := NewOrder()
			var log check.Log[int]
			var wg sync.WaitGroup
			for _, i := range order {
				wg.Go(func() { o.Step(i, func() { log.Add(i) }) })
				synctest.Wait()
			}
			wg.Wait()
			check.Equal(t, log.Values(), []int{0, 1, 2})
		}
	})
}
