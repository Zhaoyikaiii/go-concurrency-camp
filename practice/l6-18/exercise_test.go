package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCarsCannotPass(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewStation(2)
		check.True(t, !s.Board(0) && s.Board(0), "0 号应满员才发车")
		check.True(t, !s.Board(1) && s.Board(1), "1 号也可上轨道")
		check.Equal(t, s.Unload(1), 0)
		check.Equal(t, s.Unload(0), 2)
		check.Equal(t, s.Unload(1), 2)
		check.Equal(t, s.Unload(1), 0)
	})
}
