package exercise

import (
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestDeadlinesArePerClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s IdleSet
		start := time.Now()
		s.Touch("a", start)
		s.Touch("b", start)
		s.Touch("c", start)
		s.Touch("b", start.Add(4*time.Second))
		check.Equal(t, s.Expire(start.Add(5*time.Second), 5*time.Second), []string{"a", "c"})
		check.Equal(t, len(s.Expire(start.Add(6*time.Second), 5*time.Second)), 0)
		check.Equal(t, s.Expire(start.Add(9*time.Second), 5*time.Second), []string{"b"})
		check.Parallel(10, func(i int) {
			s.Touch(strconv.Itoa(i), start)
			s.Expire(start.Add(-time.Second), time.Second)
		})
	})
}
