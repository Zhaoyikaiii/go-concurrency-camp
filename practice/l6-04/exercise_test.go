package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBroadcastZero(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		NewGroup(0).Wait()
		g := NewGroup(2)
		a, b := check.Run(g.Wait), check.Run(g.Wait)
		g.Done()
		check.Pending(t, a)
		check.Pending(t, b)
		g.Done()
		<-a
		<-b
		g.Wait()
	})
}
