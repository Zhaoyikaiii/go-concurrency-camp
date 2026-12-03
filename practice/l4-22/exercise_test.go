package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestWindowAndKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLimiter(3 * time.Minute)
		now := time.Now()
		var wins atomic.Int32
		check.Parallel(50, func(int) {
			if l.Allow("a", now) {
				wins.Add(1)
			}
		})
		check.Equal(t, wins.Load(), int32(1))
		check.True(t, l.Allow("b", now), "不同键应独立")
		check.True(t, !l.Allow("a", now.Add(2*time.Minute)) && l.Allow("a", now.Add(3*time.Minute)), "窗口边界不正确")
	})
}
