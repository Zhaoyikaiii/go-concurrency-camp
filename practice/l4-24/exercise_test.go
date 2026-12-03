package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBackpressureOrReject(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBuffer(1)
		check.True(t, b.TryPut(1) && !b.TryPut(2), "满时应拒绝")
		ctx, cancel := context.WithCancel(context.Background())
		p := check.Async(func() error { return b.Put(ctx, 3) })
		check.Pending(t, p)
		cancel()
		check.Equal(t, <-p, context.Canceled)
		v, e := b.Get(context.Background())
		check.Equal(t, v, 1)
		check.Equal(t, e, nil)
		check.True(t, b.TryPut(4), "取走后应有空位")
	})
}
