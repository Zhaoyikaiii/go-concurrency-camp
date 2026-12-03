package exercise

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestSizeTimeAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		out := Batch(context.Background(), in, 2, time.Second)
		in <- 1
		in <- 2
		a := <-out
		check.Equal(t, a, []int{1, 2})
		time.Sleep(time.Hour)
		in <- 3
		start := time.Now()
		check.Equal(t, <-out, []int{3})
		check.Equal(t, time.Since(start), time.Second)
		in <- 4
		close(in)
		check.Equal(t, check.Collect(out), [][]int{{4}})
		check.Equal(t, a, []int{1, 2})
	})
}
