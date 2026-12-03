package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestAbsoluteBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		start := time.Now()
		done := check.Async(func() []int { return ReceiveUntil(ch, start.Add(3*time.Second)) })
		time.Sleep(time.Second)
		ch <- 5
		time.Sleep(time.Second)
		ch <- 7
		check.Equal(t, <-done, []int{5, 7})
		check.Equal(t, time.Since(start), 3*time.Second)
	})
}

func TestClosedInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, len(ReceiveUntil(check.Stream[int](), time.Now().Add(time.Hour))), 0)
	})
}
