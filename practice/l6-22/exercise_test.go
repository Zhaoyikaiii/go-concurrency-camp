package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestEntirePartyMustLeave(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := NewBar(5)
		var wins atomic.Int32
		check.Parallel(20, func(int) {
			if b.TrySeat() {
				wins.Add(1)
			}
		})
		check.Equal(t, wins.Load(), int32(5))
		for range 4 {
			b.Leave()
			check.True(t, !b.TrySeat(), "满座的一桌尚未离齐")
		}
		b.Leave()
		check.True(t, b.TrySeat(), "最后一人离开后可入席")
	})
}
