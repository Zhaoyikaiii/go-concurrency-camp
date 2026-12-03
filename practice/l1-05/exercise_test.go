package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestZeroIsData(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, ReadTwo(check.Stream(0)), [2]Reading{{0, true}, {0, false}})
	})
}

func TestAlreadyEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, ReadTwo(check.Stream[int]()), [2]Reading{})
	})
}
