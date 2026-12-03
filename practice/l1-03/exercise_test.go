package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOrderedAndEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, in := range [][]int{{0, 1, 2, 3, 4, 5}, {}, {2, 2, 0}} {
			out := make(chan int)
			go SendAll(out, in)
			check.Equal(t, check.Collect(out), in)
		}
	})
}
