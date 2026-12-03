package exercise

import (
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSharedCriticalSection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Chain
		var log check.Log[string]
		check.Parallel(25, func(int) { c.Run(log.Add) })
		check.Equal(t, strings.Join(log.Values(), ""), strings.Repeat("ABC", 25))
	})
}
