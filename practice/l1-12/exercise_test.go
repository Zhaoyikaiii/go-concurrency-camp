package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestEitherSide(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.Equal(t, First(nil, check.Stream(19)), 19)
		check.Equal(t, First(check.Stream(0), nil), 0)
		v := First(check.Stream(3), check.Stream(7))
		check.True(t, v == 3 || v == 7, "应来自其中一个就绪输入")
	})
}
