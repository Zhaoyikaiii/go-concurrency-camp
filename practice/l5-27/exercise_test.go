package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestContendedAndDistinct(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		keys := make([]int, 512)
		for i := range keys {
			keys[i] = i % 16
		}
		got := Counts(keys)
		check.Equal(t, len(got), 16)
		for i := range 16 {
			check.Equal(t, got[i], 32)
		}
		check.Equal(t, len(Counts(nil)), 0)
	})
}
