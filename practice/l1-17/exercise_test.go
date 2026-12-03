package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWalkAndCompare(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &Tree{2, &Tree{Value: 1}, &Tree{Value: 3}}
		b := &Tree{1, nil, &Tree{2, nil, &Tree{Value: 3}}}
		out := make(chan int)
		go Walk(a, out)
		check.Equal(t, check.Collect(out), []int{1, 2, 3})
		check.True(t, Same(a, b) && Same(nil, nil), "中序序列相同")
		check.True(t, !Same(a, nil) && !Same(&Tree{Value: 9}, b), "早期差异也要结束")
	})
}
