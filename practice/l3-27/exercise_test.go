package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReduction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		square := func(v int) int { return v * v }
		for _, w := range []int{1, 4} {
			check.Equal(t, MapReduce(check.Stream(1, 2, 3, 4), w, 5, square), 35)
		}
		check.Equal(t, MapReduce(check.Stream[int](), 2, 7, square), 7)
	})
}
