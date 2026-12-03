package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOverloadAndRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue(1, 1)
		started := make(chan struct{})
		release := make(chan struct{})
		var completed atomic.Int32
		check.True(t, q.TrySubmit(func() {
			close(started)
			<-release
			completed.Add(1)
		}), "应接纳首个任务")
		<-started
		check.True(t, q.TrySubmit(func() { completed.Add(1) }), "应允许一个排队任务")
		ok := q.TrySubmit(func() { completed.Add(100) })
		close(release)
		synctest.Wait()
		again := q.TrySubmit(func() { completed.Add(1) })
		q.Stop()
		check.True(t, !ok, "满队列应立即拒绝")
		check.True(t, again, "队列腾空后应恢复接入")
		check.Equal(t, completed.Load(), int32(3))
		check.True(t, !q.TrySubmit(func() {}), "停机后仍接纳任务")
	})
}
