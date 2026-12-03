package exercise

import (
	"sync"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNoOvertaking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate()
		tickets := []int{g.Take(), g.Take(), g.Take()}
		var log check.Log[int]
		var wg sync.WaitGroup
		for i := 2; i >= 0; i-- {
			n := i
			wg.Go(func() { g.Enter(tickets[n], func() { log.Add(n) }) })
		}
		wg.Wait()
		check.Equal(t, log.Values(), []int{0, 1, 2})
	})
}
