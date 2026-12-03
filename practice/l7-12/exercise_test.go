package exercise

import (
	"strconv"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestRankingAndCacheExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var news News
		var calls atomic.Int32
		start := time.Now()
		fetch := func(id int) string {
			calls.Add(1)
			if id <= 2 {
				return ""
			}
			return strconv.Itoa(id)
		}
		rank := []int{2, 1, 4, 3}
		want := []string{"4", "3"}
		check.Equal(t, news.Top(rank, 2, start, time.Second, fetch), want)
		first := calls.Load()
		check.Equal(t, first, int32(4))
		check.Equal(t, news.Top(rank, 2, start.Add(time.Millisecond), time.Second, fetch), want)
		check.Equal(t, calls.Load(), first)
		check.Equal(t, news.Top(rank, 2, start.Add(time.Second), time.Second, fetch), want)
		check.Equal(t, calls.Load(), first*2)
	})
}
