package exercise

import (
	"slices"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestUnevenPartitions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, in := range [][]int{{}, {5}, {4, 1, 1, -3, 12, 0, 2}} {
			want := slices.Clone(in)
			slices.Sort(want)
			got := SortFour(slices.Clone(in))
			check.True(t, slices.Equal(got, want), "分段、归并后元素应完整有序")
		}
	})
}
