package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPerIteration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, n := range []int{0, 1, 16} {
			got := Capture(n)
			slices.Sort(got)
			check.Equal(t, len(got), n)
			for i, v := range got {
				check.Equal(t, v, i)
			}
		}
	})
}
