package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestConcurrentUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Counter
		check.Equal(t, c.Value(), 0)
		check.Parallel(100, func(int) {
			for range 100 {
				c.Inc()
				_ = c.Value()
			}
		})
		check.Equal(t, c.Value(), 10000)
	})
}
