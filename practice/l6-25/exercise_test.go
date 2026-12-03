package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCloseBoardingCohort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Stop
		s.Arrive(1)
		s.Arrive(2)
		s.Arrive(3)
		var first check.Log[int]
		s.Board(2, func(v int) {
			first.Add(v)
			if v == 1 {
				s.Arrive(4)
			}
		})
		check.Equal(t, first.Values(), []int{1, 2})
		var next check.Log[int]
		s.Board(2, next.Add)
		check.Equal(t, next.Values(), []int{3, 4})
	})
}
