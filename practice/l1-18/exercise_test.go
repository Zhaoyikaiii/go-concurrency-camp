package exercise

import (
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSendBeforeReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var done atomic.Int32
		out := FanOut(100, func(i int) int {
			done.Add(1)
			return i
		})
		synctest.Wait()
		check.Equal(t, cap(out), 100)
		check.Equal(t, done.Load(), int32(100))
		got := check.Collect(out)
		slices.Sort(got)
		for i := range 100 {
			check.Equal(t, got[i], i)
		}
		check.Equal(t, len(got), 100)
	})
}
