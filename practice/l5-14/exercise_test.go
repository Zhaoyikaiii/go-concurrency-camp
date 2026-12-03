package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestConsistentPair(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Store
		s.Publish(Snapshot{1, -1})
		old := s.Load()
		check.Parallel(100, func(i int) {
			s.Publish(Snapshot{i, -i})
			v := s.Load()
			if v.A+v.B != 0 {
				t.Error("混合了不同版本")
			}
		})
		check.Equal(t, old, Snapshot{1, -1})
	})
}
