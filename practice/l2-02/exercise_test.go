package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSignedUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Total
		check.Parallel(50, func(int) {
			c.Add(5)
			_ = c.Load()
			c.Add(-2)
		})
		check.Equal(t, c.Load(), int64(150))
	})
}
