package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLastTwoLeaveTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := NewDining()
		d.Enter()
		d.Enter()
		a := check.Run(d.Finish)
		check.Pending(t, a)
		d.Finish()
		<-a
	})
}

func TestThreeDiners(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := NewDining()
		d.Enter()
		d.Enter()
		d.Enter()
		d.Finish()
		a := check.Run(d.Finish)
		check.Pending(t, a)
		d.Finish()
		<-a
	})
}
