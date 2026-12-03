package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSlowDisplay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		out := Latest(in)
		check.Pending(t, out)
		for _, n := range []int{10, 11, 12} {
			in <- n
		}
		synctest.Wait()
		check.Equal(t, <-out, 12)
		close(in)
		for range out {
		}
	})
}
