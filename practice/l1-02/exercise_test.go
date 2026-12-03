package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, p := range [][2]int{{1, 2}, {-3, 3}, {8, -1}} {
			ch := Sum(p[0], p[1])
			check.Equal(t, cap(ch), 0)
			check.Equal(t, check.Collect(ch), []int{p[0] + p[1]})
		}
	})
}
