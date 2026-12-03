package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOnePerTick(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ticks := make(chan struct{})
		var log check.Log[int]
		l := NewLeaky(2, ticks, log.Add)
		defer l.Close()
		check.True(t, l.Offer(1) && l.Offer(2) && !l.Offer(3), "队列容量应为二")
		synctest.Wait()
		check.Equal(t, len(log.Values()), 0)
		ticks <- struct{}{}
		synctest.Wait()
		check.Equal(t, log.Values(), []int{1})
		check.True(t, l.Offer(3), "释放后应能排队")
	})
}
