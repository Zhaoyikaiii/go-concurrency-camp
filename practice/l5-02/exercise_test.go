package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestDistinguishStates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, tc := range []struct {
			ch    <-chan int
			state string
			n     int
		}{{nil, "nil", 0}, {make(chan int), "waiting", 0}, {check.Stream[int](), "closed", 0}, {check.Stream(0), "value", 0}} {
			s, v := TryRead(tc.ch)
			check.Equal(t, s, tc.state)
			check.Equal(t, v, tc.n)
		}
	})
}
