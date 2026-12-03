package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBoundAndOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan int, 8)
		release := make(chan struct{})
		done := check.Async(func() []int {
			return Pool(2, []int{9, 2, 4, 3}, func(v int) int {
				started <- v
				<-release
				return v * v
			})
		})
		synctest.Wait()
		inFlight := len(started)
		close(release)
		output := <-done
		check.Equal(t, inFlight, 2)
		check.Equal(t, output, []int{81, 4, 16, 9})
		check.Equal(t, len(started), 4)
	})
}
