package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestStages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, SquareSum([]int{1, 2, 3}, false), 14)
		check.Equal(t, SquareSum([]int{1, 2, 3}, true), 4)
		check.Equal(t, SquareSum(nil, true), 0)
	})
}
