package exercise

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestDeadlineBoundary(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := After(context.Background(), time.Second)
		defer cancel()
		time.Sleep(time.Second - time.Nanosecond)
		synctest.Wait()
		check.Equal(t, ctx.Err(), nil)
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		check.True(t, errors.Is(ctx.Err(), context.DeadlineExceeded), "应在截止点报告 DeadlineExceeded")
	})
}

func TestEarlyCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, stop := context.WithCancel(context.Background())
		ctx, cancel := After(parent, time.Hour)
		defer cancel()
		stop()
		<-ctx.Done()
		check.Equal(t, ctx.Err(), context.Canceled)
		other, early := After(context.Background(), time.Hour)
		early()
		<-other.Done()
		check.Equal(t, other.Err(), context.Canceled)
	})
}
