package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFinitePrefix(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		n := 0
		in := Repeat(ctx, func() int {
			n++
			return n
		})
		check.Equal(t, check.Collect(Take(ctx, in, 3)), []int{1, 2, 3})
		cancel()
		check.Equal(t, len(check.Collect(Take(context.Background(), make(chan int), 0))), 0)
	})
}
