package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOverlappingProbes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		got := Check([]string{"slow", "fast"}, func(s string) bool {
			if s == "slow" {
				<-ready
				return false
			}
			close(ready)
			return true
		})
		check.Equal(t, got, map[string]bool{"slow": false, "fast": true})
		check.Equal(t, len(Check(nil, func(string) bool { return true })), 0)
	})
}
