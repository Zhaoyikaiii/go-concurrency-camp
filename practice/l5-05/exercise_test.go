package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCopiesShareState(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := NewHandle()
		a.Inc()
		b := a
		check.Parallel(40, func(i int) {
			if i%2 == 0 {
				a.Inc()
			} else {
				b.Inc()
			}
		})
		check.Equal(t, a.Value(), 41)
		check.Equal(t, b.Value(), 41)
	})
}
