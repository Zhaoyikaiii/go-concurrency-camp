package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSnapshotOwnership(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Stats
		check.Parallel(40, func(int) {
			s.Inc("a")
			s.Inc("b")
			_ = s.Snapshot()
		})
		snap := s.Snapshot()
		check.Equal(t, snap, map[string]int{"a": 40, "b": 40})
		snap["a"] = 1
		check.Equal(t, s.Snapshot()["a"], 40)
	})
}
