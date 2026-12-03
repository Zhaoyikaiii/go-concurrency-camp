package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBuildOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		get := NewLookup(func() map[int]int {
			calls.Add(1)
			return map[int]int{255: 8}
		})
		check.Equal(t, calls.Load(), int32(0))
		check.Parallel(80, func(int) {
			if get(255) != 8 {
				t.Error("尚未完整初始化")
			}
		})
		check.Equal(t, get(0), 0)
		check.Equal(t, calls.Load(), int32(1))
	})
}
