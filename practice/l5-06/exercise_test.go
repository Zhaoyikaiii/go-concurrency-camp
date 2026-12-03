package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNoOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := make(chan struct{})
		var log check.Log[int]
		done := check.Run(func() {
			Rounds(2, 3, func(r, i int) {
				log.Add(r)
				if r == 0 && i == 1 {
					<-hold
				}
			})
		})
		synctest.Wait()
		before := log.Values()
		close(hold)
		<-done
		check.Equal(t, before, []int{0, 0, 0})
		check.Equal(t, log.Values(), []int{0, 0, 0, 1, 1, 1})
	})
}
