package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNoLostIDs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := AppendAll(256)
		slices.Sort(got)
		check.Equal(t, len(got), 256)
		for i, v := range got {
			check.Equal(t, v, i)
		}
	})
}
