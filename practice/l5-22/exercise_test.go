package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRectangular(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := Multiply([][]int{{1, 2, 3}, {0, 1, 0}}, [][]int{{1, 0}, {2, 1}, {0, 3}})
		check.Equal(t, got, [][]int{{5, 11}, {2, 1}})
	})
}
