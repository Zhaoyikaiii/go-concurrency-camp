package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBothArrive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRendezvous()
		var log check.Log[string]
		a := check.Run(func() { r.Meet(func() { log.Add("A") }, func() { log.Add("a") }) })
		check.Pending(t, a)
		b := check.Run(func() { r.Meet(func() { log.Add("B") }, func() { log.Add("b") }) })
		<-a
		<-b
		got := log.Values()
		check.Equal(t, len(got), 4)
		check.Equal(t, got[:2], []string{"A", "B"})
		slices.Sort(got[2:])
		check.Equal(t, got[2:], []string{"a", "b"})
	})
}
