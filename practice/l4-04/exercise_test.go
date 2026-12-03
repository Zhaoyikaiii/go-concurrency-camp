package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestInputAndOutputWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, in := range []<-chan int{make(chan int), check.Stream(7)} {
			ctx, cancel := context.WithCancel(context.Background())
			out := Relay(ctx, in)
			synctest.Wait()
			cancel()
			synctest.Wait()
			_, ok := <-out
			check.True(t, !ok, "取消后应关闭")
		}
		check.Equal(t, check.Collect(Relay(context.Background(), check.Stream(0, 4))), []int{0, 4})
	})
}
