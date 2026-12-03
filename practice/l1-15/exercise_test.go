package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLateProducer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		out := Combine(func(ch chan<- int) { ch <- 1 }, func(ch chan<- int) {
			<-release
			ch <- 2
		})
		check.Equal(t, <-out, 1)
		close(release)
		check.Equal(t, check.Collect(out), []int{2})
	})
}

func TestAllTwenty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		send := func(ch chan<- int) {
			for i := range 10 {
				ch <- i
			}
		}
		got := check.Collect(Combine(send, send))
		slices.Sort(got)
		for i := range 10 {
			check.Equal(t, slices.Index(got, i), 2*i)
		}
		check.Equal(t, len(got), 20)
	})
}
