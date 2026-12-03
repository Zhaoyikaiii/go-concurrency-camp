package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestAllMustArrive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		NewBarrier(1).Arrive()
		b := NewBarrier(3)
		a, d := check.Run(b.Arrive), check.Run(b.Arrive)
		check.Pending(t, a)
		check.Pending(t, d)
		b.Arrive()
		<-a
		<-d
	})
}
