package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestOneDecision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLobby(2, time.Hour)
		a := check.Async(l.Join)
		check.Pending(t, a)
		check.True(t, l.Join() && <-a, "两人到齐应开局")
		lost := NewLobby(3, time.Second)
		b := check.Async(lost.Join)
		check.True(t, !<-b && !lost.Join(), "超时后结局应固定")
	})
}
