package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNaturalEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		check.Equal(t, check.Collect(Square(ctx, Generate(ctx, 2, 3))), []int{4, 9})
	})
}

func TestNoReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		out := Square(ctx, Generate(ctx, 1, 2, 3))
		synctest.Wait()
		cancel()
		synctest.Wait()
		select {
		case <-out:
		default:
			t.Fatal("取消后阶段仍未收尾")
		}
	})
}
