package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReplayReturnsOriginalResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var m Machine
		check.Equal(t, m.Append("a", 1, "A"), "A")
		check.Equal(t, m.Append("b", 1, "B"), "AB")
		check.Equal(t, m.Append("a", 1, "A"), "A")
		check.Parallel(12, func(i int) { m.Append("a", 2, "C") })
		check.Equal(t, m.Read(), "ABC")
		check.Equal(t, m.Append("a", 2, "C"), "ABC")
	})
}
