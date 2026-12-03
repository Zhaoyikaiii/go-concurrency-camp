package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFilter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct{ in, want []int }{{[]int{0, 2, 4}, []int{}}, {[]int{-3, 5, 5, 2}, []int{-3, 5, 5}}} {
			got := check.Collect(Odds(tc.in))
			slices.Sort(got)
			check.Equal(t, got, tc.want)
		}
	})
}
