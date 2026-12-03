package exercise

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestWindowGroupsKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var batches check.Log[[]string]
		b := NewBatcher(time.Second, func(keys []string) map[string]int {
			sorted := slices.Clone(keys)
			slices.Sort(sorted)
			batches.Add(sorted)
			return map[string]int{"a": 10, "b": 20}
		})
		a := check.Async(func() int { return b.Get("a") })
		bb := check.Async(func() int { return b.Get("b") })
		another := check.Async(func() int { return b.Get("a") })
		synctest.Wait()
		before := len(batches.Values())
		time.Sleep(time.Second)
		check.Equal(t, []int{<-a, <-bb, <-another}, []int{10, 20, 10})
		check.Equal(t, before, 0)
		single := check.Async(func() int { return b.Get("b") })
		check.Equal(t, <-single, 20)
		b.Stop()
		check.Equal(t, batches.Values(), [][]string{{"a", "b"}, {"b"}})
	})
}
