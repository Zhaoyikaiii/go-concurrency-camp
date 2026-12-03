package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRepeatedStages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, check.Collect(Chain(check.Stream(0, 8), 5)), []int{5, 13})
		check.Equal(t, check.Collect(Chain(check.Stream(-1), 0)), []int{-1})
	})
}
