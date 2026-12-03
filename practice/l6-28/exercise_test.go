package exercise

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNecessarySwitches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLight()
		var log check.Log[string]
		for _, r := range []int{1, 1, 2, 2, 1} {
			l.Cross(r, func() { log.Add(fmt.Sprint("T", r)) }, func() { log.Add(fmt.Sprint("P", r)) })
		}
		check.Equal(t, log.Values(), []string{"P1", "P1", "T2", "P2", "P2", "T1", "P1"})
	})
}

func TestSafeCrossings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLight()
		var green atomic.Int32
		green.Store(1)
		check.Parallel(60, func(i int) {
			r := int32(1 + i%2)
			l.Cross(int(r), func() { green.Store(r) }, func() {
				if green.Load() != r {
					t.Error("红灯过路")
				}
				runtime.Gosched()
				if green.Load() != r {
					t.Error("通过过程中切换了道路")
				}
			})
		})
	})
}
