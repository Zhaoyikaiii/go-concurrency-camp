package exercise

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestBurstThenRefill(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBucket(3, time.Second)
		defer b.Close()
		start := time.Now()
		for range 3 {
			check.Equal(t, b.Wait(context.Background()), nil)
		}
		check.Equal(t, time.Now(), start)
		ctx, cancel := context.WithCancel(context.Background())
		w := check.Async(func() error { return b.Wait(ctx) })
		check.Pending(t, w)
		cancel()
		check.Equal(t, <-w, context.Canceled)
		check.Equal(t, b.Wait(context.Background()), nil)
		check.Equal(t, time.Since(start), time.Second)
	})
}
