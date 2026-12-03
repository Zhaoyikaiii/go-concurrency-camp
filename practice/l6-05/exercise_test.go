package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRendezvous(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewChannel(0)
		s := check.Run(func() { c.Send(8) })
		check.Pending(t, s)
		check.Equal(t, c.Receive(), 8)
		<-s
	})
}

func TestFiniteBuffer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewChannel(2)
		c.Send(1)
		c.Send(2)
		s := check.Run(func() { c.Send(3) })
		check.Pending(t, s)
		check.Equal(t, c.Receive(), 1)
		<-s
		check.Equal(t, []int{c.Receive(), c.Receive()}, []int{2, 3})
	})
}
