package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestNoLastAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string)
		start := time.Now()
		done := check.Async(func() int { return Quiz([]string{"a", "b"}, ch, 5*time.Second) })
		ch <- "a"
		check.Equal(t, <-done, 1)
		check.Equal(t, time.Since(start), 5*time.Second)
	})
}

func TestEarlyFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, Quiz([]string{"a", "b"}, check.Stream("x", "b"), time.Hour), 1)
	})
}
