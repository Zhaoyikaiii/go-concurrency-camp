package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestAllOrNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewWeighted(5)
		s.Acquire(3)
		wait := check.Run(func() { s.Acquire(3) })
		check.Pending(t, wait)
		s.Release(1)
		<-wait
		s.Release(5)
		s.Acquire(5)
		s.Release(5)
	})
}
