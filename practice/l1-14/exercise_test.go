package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReadyCases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, SelectTrace(), []int{3, 2, 1})
	})
}
