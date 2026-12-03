package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestDuplicatesAndTail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, check.Collect(MergeSorted(check.Stream(1, 4, 4), check.Stream(2, 4, 9))), []int{1, 2, 4, 4, 4, 9})
		check.Equal(t, check.Collect(MergeSorted(check.Stream[int](), check.Stream(0))), []int{0})
	})
}
