package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOccupancyAndWalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRoom(3, 1)
		check.True(t, r.Add("a", Point{0, 0}) && r.Add("b", Point{2, 0}), "创建机器人失败")
		check.True(t, !r.Add("a", Point{1, 0}) && !r.Move("a", Point{-1, 0}) && !r.Move("a", Point{2, 0}), "重名、墙或非单位步应拒绝")
		var wins atomic.Int32
		check.Parallel(2, func(i int) {
			if r.Move([]string{"a", "b"}[i], []Point{{1, 0}, {-1, 0}}[i]) {
				wins.Add(1)
			}
		})
		check.Equal(t, wins.Load(), int32(1))
		a, ok := r.Position("a")
		check.True(t, ok, "a 应存在")
		b, _ := r.Position("b")
		check.True(t, a != b, "机器人重合")
	})
}
