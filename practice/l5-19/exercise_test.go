package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPixelsAreStable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, w := range []int{1, 2, 8} {
			got := Rows(3, 2, w, func(x, y int) int { return y*10 + x })
			check.Equal(t, got, []int{0, 1, 2, 10, 11, 12})
		}
	})
}
