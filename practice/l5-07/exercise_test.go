package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSmallQueues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, capacity := range []int{0, 1, 2} {
			got := CollectWorkers(6, capacity)
			slices.Sort(got)
			check.Equal(t, got, []int{0, 1, 2, 3, 4, 5})
		}
	})
}
