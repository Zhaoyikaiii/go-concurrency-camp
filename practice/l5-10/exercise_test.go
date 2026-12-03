package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestUniqueTickets(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var a Allocator
		var log check.Log[int]
		check.Parallel(100, func(int) { log.Add(a.Next()) })
		got := log.Values()
		slices.Sort(got)
		for i, v := range got {
			check.Equal(t, v, i+1)
		}
	})
}
