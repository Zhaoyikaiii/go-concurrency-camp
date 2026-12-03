package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRememberFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cause := errors.New("offline")
		var calls atomic.Int32
		get := Lazy(func() (string, error) {
			calls.Add(1)
			return "", cause
		})
		check.Parallel(30, func(int) {
			_, err := get()
			if !errors.Is(err, cause) {
				t.Error("等待者应得到首次错误")
			}
		})
		check.Equal(t, calls.Load(), int32(1))
	})
}
