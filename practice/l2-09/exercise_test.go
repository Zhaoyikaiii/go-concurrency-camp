package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestConservation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBank([]int{100, 100})
		check.True(t, !b.Transfer(0, 1, 101) && !b.Transfer(1, 0, -1), "无效转账必须拒绝")
		check.Parallel(40, func(i int) { b.Transfer(i%2, 1-i%2, 1) })
		check.Equal(t, b.Balances(), []int{100, 100})
		snap := b.Balances()
		snap[0] = 0
		check.Equal(t, b.Balances()[0], 100)
	})
}
