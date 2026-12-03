package exercise

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestDrainBeforeReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewProcessor()
		entered, release := make(chan struct{}), make(chan struct{})
		check.True(t, p.Submit(func(context.Context) {
			close(entered)
			<-release
		}), "应接纳任务")
		<-entered
		finished := check.Async(func() error { return p.Shutdown(context.Background()) })
		check.Pending(t, finished)
		admitted := p.Submit(func(context.Context) {})
		close(release)
		check.Equal(t, <-finished, nil)
		check.True(t, !admitted, "排空期间应关闭接入")
	})
}

func TestDeadlineCancelsActiveWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewProcessor()
		entered := make(chan struct{})
		ended := make(chan error, 1)
		p.Submit(func(ctx context.Context) {
			close(entered)
			<-ctx.Done()
			ended <- ctx.Err()
		})
		<-entered
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		check.True(t, errors.Is(p.Shutdown(ctx), context.DeadlineExceeded), "应报告排空截止")
		stopErr := <-ended
		check.True(t, errors.Is(stopErr, context.Canceled) || errors.Is(stopErr, context.DeadlineExceeded), "任务应得到取消通知")
	})
}
