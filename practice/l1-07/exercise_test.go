package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestEmptyAndRepeated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, check.Collect(Generate()), []int{})
		check.Equal(t, check.Collect(Generate(9, 0, 9)), []int{9, 0, 9})
	})
}
