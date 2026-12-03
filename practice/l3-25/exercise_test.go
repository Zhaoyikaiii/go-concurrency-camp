package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLogsAndTermination(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log check.Log[int]
		out := Tap(context.Background(), check.Stream(3, 0, 2), log.Add)
		check.Equal(t, check.Collect(out), []int{3, 0, 2})
		check.Equal(t, log.Values(), []int{3, 0, 2})
		Drain(context.Background(), check.Stream[int]())
		ctx, cancel := context.WithCancel(context.Background())
		done := check.Run(func() { Drain(ctx, make(chan int)) })
		check.Pending(t, done)
		cancel()
		<-done
	})
}
