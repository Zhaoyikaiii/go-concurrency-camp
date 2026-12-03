package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestReentryWithWriter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s ReadState
		s.Write(3)
		s.Read(func(old int) {
			done := check.Run(func() { s.Write(4) })
			<-done
			check.Equal(t, old, 3)
			s.Read(func(v int) { check.Equal(t, v, 4) })
		})
	})
}
