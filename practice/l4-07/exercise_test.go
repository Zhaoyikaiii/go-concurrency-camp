package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCleanupPrecedesClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		release := make(chan struct{})
		out := Producers(ctx, func(c context.Context, ch chan<- int) {
			ch <- 1
			<-c.Done()
			<-release
		}, func(c context.Context, ch chan<- int) { <-c.Done() })
		check.Equal(t, <-out, 1)
		cancel()
		check.Pending(t, out)
		close(release)
		_, ok := <-out
		check.True(t, !ok, "清理之后应关闭")
	})
}
