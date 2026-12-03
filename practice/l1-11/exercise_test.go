package exercise

import (
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestAlternation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, n := range []int{0, 1, 3, 8} {
			var log check.Log[string]
			Alternate(n, func() { log.Add("foo") }, func() { log.Add("bar") })
			check.Equal(t, strings.Join(log.Values(), ""), strings.Repeat("foobar", n))
		}
	})
}
