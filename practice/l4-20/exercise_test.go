package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestRateVersusConcurrency(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var times check.Log[time.Time]
		var active atomic.Int32
		var overlap atomic.Bool
		Pace([]int{1, 2, 3}, time.Second, func(int) {
			times.Add(time.Now())
			if active.Add(1) > 1 {
				overlap.Store(true)
			}
			time.Sleep(2 * time.Second)
			active.Add(-1)
		})
		ts := times.Values()
		check.Equal(t, len(ts), 3)
		for i := 1; i < 3; i++ {
			check.True(t, ts[i].Sub(ts[i-1]) >= time.Second, "启动间隔太短")
		}
		check.True(t, overlap.Load(), "慢任务期间仍应启动下一项")
	})
}
