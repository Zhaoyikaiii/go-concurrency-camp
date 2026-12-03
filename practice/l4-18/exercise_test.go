package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCancelWaiter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewSemaphore(2)
		bg := context.Background()
		check.Equal(t, s.Acquire(bg), nil)
		check.Equal(t, s.Acquire(bg), nil)
		ctx, cancel := context.WithCancel(bg)
		waiting := check.Async(func() error { return s.Acquire(ctx) })
		check.Pending(t, waiting)
		cancel()
		check.Equal(t, <-waiting, context.Canceled)
		s.Release()
		check.Equal(t, s.Acquire(bg), nil)
		s.Release()
		s.Release()
	})
}
