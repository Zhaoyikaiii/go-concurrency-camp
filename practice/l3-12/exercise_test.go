package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBatchBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var started check.Log[int]
		done := check.Async(func() []int {
			return Batches([]int{1, 2, 3, 4, 5}, 2, func(v int) int {
				started.Add(v)
				if v == 2 {
					<-release
				}
				return 2 * v
			})
		})
		synctest.Wait()
		got := started.Values()
		slices.Sort(got)
		check.Equal(t, got, []int{1, 2})
		close(release)
		check.Equal(t, <-done, []int{2, 4, 6, 8, 10})
	})
}
