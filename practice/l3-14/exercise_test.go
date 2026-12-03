package exercise

import (
	"errors"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestContinuesAfterError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, n := Reduce(check.Stream(Result{4, nil}, Result{99, errors.New("bad")}, Result{-1, nil}))
		check.Equal(t, [2]int{s, n}, [2]int{3, 1})
		s, n = Reduce(check.Stream[Result]())
		check.Equal(t, [2]int{s, n}, [2]int{})
	})
}
