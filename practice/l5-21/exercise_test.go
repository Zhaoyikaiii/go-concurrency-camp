package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestExactRoundTrips(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, n := range []int{0, 1, 35} {
			var seen atomic.Int32
			Ping(n, func() { seen.Add(1) })
			check.Equal(t, int(seen.Load()), n)
		}
	})
}
