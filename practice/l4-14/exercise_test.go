package exercise

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWaitForCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("first")
		started := make(chan struct{})
		var cleaned atomic.Bool
		err := FirstError(context.Background(), func(c context.Context) error {
			close(started)
			<-c.Done()
			cleaned.Store(true)
			return c.Err()
		}, func(context.Context) error {
			<-started
			return cause
		})
		check.True(t, errors.Is(err, cause) && cleaned.Load(), "应保留首错并等待清理")
		check.Equal(t, FirstError(context.Background()), nil)
	})
}
