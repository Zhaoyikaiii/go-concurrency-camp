package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestExactCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 3)
		Fill(ch, []int{4, 5, 6})
		check.Equal(t, []int{<-ch, <-ch, <-ch}, []int{4, 5, 6})
	})
}

func TestFullBufferWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 2)
		done := check.Run(func() { Fill(ch, []int{4, 5, 6}) })
		check.Pending(t, done)
		check.Equal(t, <-ch, 4)
		<-done
		check.Equal(t, []int{<-ch, <-ch}, []int{5, 6})
	})
}
