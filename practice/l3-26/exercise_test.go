package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestInclusiveThreshold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, check.Collect(Squares(context.Background(), 9)), []int{1, 4, 9})
		check.Equal(t, check.Collect(Squares(context.Background(), 0)), []int{})
		ctx, cancel := context.WithCancel(context.Background())
		out := Squares(ctx, 10000)
		_ = <-out
		cancel()
		for range out {
		}
	})
}
