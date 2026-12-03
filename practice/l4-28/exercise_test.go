package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCapAndCollect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := errors.New("a"), errors.New("b")
		hold := make(chan struct{})
		var started atomic.Int32
		task := func(e error) func() error {
			return func() error {
				started.Add(1)
				<-hold
				return e
			}
		}
		out := check.Async(func() error { return LimitedErrors(2, task(a), task(nil), task(b)) })
		synctest.Wait()
		peak := started.Load()
		close(hold)
		err := <-out
		check.Equal(t, peak, int32(2))
		check.True(t, errors.Is(err, a) && errors.Is(err, b), "两个失败都要保留")
	})
}
