package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndependentInputs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := make(chan int)
		out := Merge(slow, check.Stream(2, 2))
		check.Equal(t, <-out, 2)
		check.Equal(t, <-out, 2)
		slow <- 9
		close(slow)
		check.Equal(t, check.Collect(out), []int{9})
		check.Equal(t, check.Collect(Merge()), []int{})
	})
}
