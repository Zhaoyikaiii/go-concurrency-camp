package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPrivateReplies(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := NewOwnerAccount(3)
		var wins atomic.Int32
		check.Parallel(20, func(int) {
			if a.Withdraw(1) {
				wins.Add(1)
			}
		})
		check.Equal(t, wins.Load(), int32(3))
		a.Close()
		check.True(t, !a.Withdraw(1), "关闭后的请求应返回")
	})
}
