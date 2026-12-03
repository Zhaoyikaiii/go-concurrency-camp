package exercise

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestLateResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := make(chan struct{})
		start := time.Now()
		_, err := WithTimeout(time.Second, func() int {
			<-hold
			return 7
		})
		check.Equal(t, err, context.DeadlineExceeded)
		check.Equal(t, time.Since(start), time.Second)
		close(hold)
		v, err := WithTimeout(time.Hour, func() int { return 3 })
		check.Equal(t, err, nil)
		check.Equal(t, v, 3)
	})
}
