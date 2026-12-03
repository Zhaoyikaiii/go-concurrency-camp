package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLateSendersExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := make(chan struct{})
		v := FirstResult(func() int {
			<-hold
			return 1
		}, func() int { return 2 })
		check.Equal(t, v, 2)
		close(hold)
		synctest.Wait()
	})
}
