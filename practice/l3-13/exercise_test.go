package exercise

import (
	"errors"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestJoined(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := errors.New("a"), errors.New("b")
		release := make(chan struct{})
		got := AllErrors(func() error {
			<-release
			return a
		}, func() error {
			close(release)
			return b
		}, func() error { return nil })
		check.True(t, errors.Is(got, a) && errors.Is(got, b), "两个错误都应可查询")
		check.Equal(t, AllErrors(), nil)
	})
}
