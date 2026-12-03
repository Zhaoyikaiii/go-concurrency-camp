package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFlatten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		outer := check.Stream[<-chan int](check.Stream(1, 2), check.Stream[int](), check.Stream(3))
		check.Equal(t, check.Collect(Bridge(context.Background(), outer)), []int{1, 2, 3})
	})
}

func TestCancelWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		inner := make(chan int)
		out := Bridge(ctx, check.Stream[<-chan int](inner))
		synctest.Wait()
		cancel()
		check.Equal(t, check.Collect(out), []int{})
	})
}
