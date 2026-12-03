package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestControlledTicks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ticks := make(chan struct{})
		out := Countdown(2, ticks)
		check.Equal(t, <-out, 2)
		check.Pending(t, out)
		ticks <- struct{}{}
		check.Equal(t, <-out, 1)
		ticks <- struct{}{}
		check.Equal(t, check.Collect(out), []int{0})
		check.Equal(t, check.Collect(Countdown(3, check.Stream[struct{}]())), []int{3})
	})
}
