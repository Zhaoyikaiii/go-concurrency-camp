package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPathLength(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, n := range []int{0, 1, 16, 256} {
			check.Equal(t, Stages(n, 5), 5+n)
		}
	})
}
