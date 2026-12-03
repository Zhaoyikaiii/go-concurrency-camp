package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRoundRobin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := make(chan int, 4), make(chan int, 4)
		Dispatch(check.Stream(1, 2, 3, 4), a, b, true)
		check.Equal(t, []int{<-a, <-a}, []int{1, 3})
		check.Equal(t, []int{<-b, <-b}, []int{2, 4})
	})
}

func TestReadyOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := make(chan int, 3)
		Dispatch(check.Stream(5, 6), nil, b, false)
		check.Equal(t, []int{<-b, <-b}, []int{5, 6})
	})
}
