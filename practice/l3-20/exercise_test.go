package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBothReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := Tee(context.Background(), check.Stream(1, 2, 2))
		first := check.Async(func() []int { return check.Collect(a) })
		check.Equal(t, check.Collect(b), []int{1, 2, 2})
		check.Equal(t, <-first, []int{1, 2, 2})
	})
}

func TestAbandonedReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		a, b := Tee(ctx, check.Stream(5, 6))
		synctest.Wait()
		cancel()
		_ = check.Collect(a)
		_ = check.Collect(b)
	})
}
