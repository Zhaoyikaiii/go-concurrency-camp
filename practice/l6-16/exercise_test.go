package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPriorityAndRemainder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Santa
		check.Parallel(8, func(int) { s.Arrive("deer") })
		check.Equal(t, s.Next(), "")
		check.Parallel(6, func(int) { s.Arrive("elf") })
		s.Arrive("deer")
		check.Equal(t, []string{s.Next(), s.Next(), s.Next(), s.Next()}, []string{"deer", "elf", "elf", ""})
	})
}
