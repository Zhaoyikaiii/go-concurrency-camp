package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCapacityAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := NewTracker(map[string]int{"a": 2})
		var wins atomic.Int32
		check.Parallel(12, func(int) {
			if tr.Load("a", 1) {
				wins.Add(1)
			}
		})
		check.Equal(t, wins.Load(), int32(2))
		v, ok := tr.Free("a")
		check.True(t, ok && v == 0, "已满")
		check.True(t, !tr.Load("b", 1), "未知车辆")
		tr.Close()
		tr.Close()
		_, ok = tr.Free("a")
		check.True(t, !ok, "关闭后应返回")
	})
}
