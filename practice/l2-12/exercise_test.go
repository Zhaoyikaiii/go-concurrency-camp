package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWaitForFunds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := NewWallet()
		done := check.Run(func() { w.Take(50) })
		w.Deposit(40)
		check.Pending(t, done)
		w.Deposit(10)
		<-done
		again := check.Run(func() { w.Take(1) })
		check.Pending(t, again)
		w.Deposit(1)
		<-again
	})
}
