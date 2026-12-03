package exercise

import (
	"errors"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestDistinctErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := errors.New("left"), errors.New("right")
		gate := make(chan struct{})
		out := WriteBoth(check.WriterFunc(func([]byte) (int, error) {
			<-gate
			return 0, a
		}), check.WriterFunc(func([]byte) (int, error) {
			close(gate)
			return 0, b
		}), []byte("x"))
		check.True(t, errors.Is(out[0], a) && errors.Is(out[1], b), "错误应属于各自的 writer")
	})
}
