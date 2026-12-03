package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestStagesOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := make(chan struct{})
		var log check.Log[int]
		Process(3, func(i int) int {
			if i == 1 {
				<-first
			}
			return i
		}, func(v int) {
			log.Add(v)
			if v == 0 {
				close(first)
			}
		})
		check.Equal(t, log.Values(), []int{0, 1, 2})
	})
}
