package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRatioIsAtomic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Center
		check.True(t, !c.ChildIn(), "没有成人")
		c.AdultIn()
		c.AdultIn()
		var admitted atomic.Int32
		check.Parallel(20, func(int) {
			if c.ChildIn() {
				admitted.Add(1)
			}
		})
		check.Equal(t, admitted.Load(), int32(6))
		check.True(t, !c.AdultOut(), "人数仍满")
		for range 3 {
			c.ChildOut()
		}
		check.True(t, c.AdultOut() && !c.AdultOut(), "只能一名成人离开")
	})
}
