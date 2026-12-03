package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOneBlockedRootDoesNotHideAnother(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		out := Usage([]string{"slow", "fast"}, func(root string, emit func(int)) {
			if root == "slow" {
				<-release
				emit(7)
				return
			}
			emit(2)
			emit(3)
		})
		check.Equal(t, <-out, Progress{"fast", 2})
		check.Equal(t, <-out, Progress{"fast", 5})
		close(release)
		check.Equal(t, check.Collect(out), []Progress{{"slow", 7}})
		check.Equal(t, len(check.Collect(Usage(nil, func(string, func(int)) {}))), 0)
	})
}
