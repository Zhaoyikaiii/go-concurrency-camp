package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWithdrawAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := NewAccount(100)
		var won atomic.Int32
		check.Parallel(2, func(int) {
			if a.Withdraw(80) {
				won.Add(1)
			}
		})
		check.Equal(t, won.Load(), int32(1))
		check.Equal(t, a.Balance(), 20)
		check.True(t, !a.Withdraw(-1) && a.Close() && !a.Close() && !a.Withdraw(1), "销户及无效金额的语义不正确")
	})
}
