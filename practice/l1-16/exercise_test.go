package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneSideCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := make(chan int)
		out := CombineTagged(check.Stream(0, 2), b)
		check.Equal(t, <-out, Item{0, 0})
		check.Equal(t, <-out, Item{0, 2})
		b <- 4
		close(b)
		check.Equal(t, check.Collect(out), []Item{{1, 4}})
	})
}

func TestEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, check.Collect(CombineTagged(check.Stream[int](), check.Stream[int]())), []Item{})
	})
}
