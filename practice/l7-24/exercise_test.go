package exercise

import (
	"strconv"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCompareVersionAtomically(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s KV
		v, rev := s.Get("k")
		check.Equal(t, v, "")
		check.Equal(t, rev, 0)
		check.True(t, s.Put("k", "base", 0), "初始化失败")
		var winners atomic.Int32
		check.Parallel(12, func(i int) {
			if s.Put("k", strconv.Itoa(i), 1) {
				winners.Add(1)
			}
		})
		check.Equal(t, winners.Load(), int32(1))
		v, rev = s.Get("k")
		check.Equal(t, rev, 2)
		check.True(t, v != "base", "获胜更新未保存")
		check.True(t, !s.Put("k", "late", 1), "过时版本覆盖了值")
	})
}
