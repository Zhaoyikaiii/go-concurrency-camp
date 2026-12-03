package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestSharedBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBudget(10 * time.Second)
		var total atomic.Int64
		check.Parallel(4, func(int) { total.Add(int64(b.Reserve("free", 6*time.Second, false))) })
		check.Equal(t, time.Duration(total.Load()), 10*time.Second)
		b.Refund("free", 2*time.Second)
		check.Equal(t, b.Reserve("free", 3*time.Second, false), 2*time.Second)
		check.Equal(t, b.Reserve("other", 6*time.Second, false), 6*time.Second)
		check.Equal(t, b.Reserve("vip", time.Hour, true), time.Hour)
	})
}
