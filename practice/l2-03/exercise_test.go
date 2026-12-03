package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNeverDecreases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var m Max
		m.Update(9)
		m.Update(2)
		check.Equal(t, m.Load(), 9)
		check.Parallel(100, func(i int) {
			m.Update(i)
			_ = m.Load()
		})
		check.Equal(t, m.Load(), 99)
	})
}
