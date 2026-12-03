package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestTenPasses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var got check.Log[[2]int]
		PingPong(10, func(p, b int) { got.Add([2]int{p, b}) })
		var want [][2]int
		for i := 1; i <= 10; i++ {
			want = append(want, [2]int{(i - 1) % 2, i})
		}
		check.Equal(t, got.Values(), want)
	})
}

func TestNoBall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		PingPong(0, func(int, int) { t.Error("空局不应传球") })
	})
}
