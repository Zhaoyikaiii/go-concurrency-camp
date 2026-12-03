package exercise

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndividualBudgets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("again")
		var a, b atomic.Int32
		got := RetryAll(context.Background(), 2, []Job{{1, func(context.Context) error {
			if a.Add(1) == 1 {
				return cause
			}
			return nil
		}}, {2, func(context.Context) error {
			b.Add(1)
			return cause
		}}})
		check.Equal(t, len(got), 2)
		check.True(t, got[0] == nil && errors.Is(got[1], cause), "最终结果未对齐")
		check.Equal(t, a.Load(), int32(2))
		check.Equal(t, b.Load(), int32(3))
	})
}

func TestCancelBetweenAttempts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var n atomic.Int32
		got := RetryAll(ctx, 1, []Job{{4, func(context.Context) error {
			n.Add(1)
			cancel()
			return context.Canceled
		}}})
		check.Equal(t, n.Load(), int32(1))
		check.True(t, errors.Is(got[0], context.Canceled), "应报告取消")
	})
}
