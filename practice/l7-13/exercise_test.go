package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestConcurrentRenewal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Sessions
		start := time.Now()
		s.Touch("silent", start)
		s.Touch("alive", start)
		s.Touch("alive", start.Add(4*time.Second))
		check.Equal(t, s.Sweep(start.Add(5*time.Second), 5*time.Second), 1)
		check.True(t, !s.Has("silent") && s.Has("alive"), "扫描应保留续期会话")
		check.Parallel(20, func(i int) {
			s.Touch("alive", start.Add(5*time.Second))
			s.Sweep(start.Add(6*time.Second), 5*time.Second)
			_ = s.Has("alive")
		})
		check.True(t, s.Has("alive"), "并发续期被过期扫描覆盖")
		check.Equal(t, s.Sweep(start.Add(10*time.Second), 5*time.Second), 1)
	})
}
