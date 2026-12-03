package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestStopAtQuota(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var seq atomic.Int32
		got := FirstOdds(4, 100, func() int { return int(seq.Add(1)) })
		check.Equal(t, len(got), 100)
		for _, v := range got {
			check.True(t, v%2 != 0, "只能交付奇数")
		}
		check.Equal(t, len(FirstOdds(2, 0, func() int {
			t.Error("零配额无需工作")
			return 1
		})), 0)
	})
}
