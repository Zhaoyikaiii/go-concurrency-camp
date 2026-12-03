package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReverseOrders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewScores(3)
		check.Parallel(100, func(i int) {
			if i%2 == 0 {
				s.Apply([]int{0, 1})
			} else {
				s.Apply([]int{1, 0})
			}
			a := s.Snapshot()
			if a[0] != a[1] {
				t.Error("读到了半份更新")
			}
		})
		check.Equal(t, s.Snapshot(), []int{100, 100, 0})
	})
}
