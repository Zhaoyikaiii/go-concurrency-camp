package exercise

import (
	"strconv"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestTermAndLogFreshness(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		v := NewVoter(3, 2, 7)
		check.True(t, !v.RequestVote(4, "stale-log", 1, 99), "先比较末条日志任期")
		check.Equal(t, v.Term(), 4)
		check.True(t, !v.RequestVote(3, "old-term", 9, 9), "应拒绝旧任期")
		check.True(t, !v.RequestVote(4, "short", 2, 6), "末条同任期但索引过旧")
		check.True(t, v.RequestVote(4, "a", 2, 7) && v.RequestVote(4, "a", 2, 7), "同一候选人的重试应成功")
		check.True(t, !v.RequestVote(4, "b", 3, 1), "同一任期重复投票")
		var winners atomic.Int32
		check.Parallel(10, func(i int) {
			if v.RequestVote(5, strconv.Itoa(i), 3, 1) {
				winners.Add(1)
			}
		})
		check.Equal(t, winners.Load(), int32(1))
	})
}
