package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCapacityAndFIFO(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewShop()
		for i := range 20 {
			check.True(t, s.Enter(i), "应能入店")
		}
		check.True(t, !s.Enter(20), "店已满")
		for i := range 6 {
			v, ok := s.SeatNext()
			check.True(t, ok && v == i, "沙发与站队的先后丢失")
		}
		check.True(t, !s.Enter(21), "离开沙发仍在店内")
		s.Leave(0)
		check.True(t, s.Enter(21), "离店才腾出名额")
	})
}
