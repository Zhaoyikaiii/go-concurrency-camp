package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestOverwritesOldest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRing(3)
		for i := 1; i <= 5; i++ {
			r.Write(i)
		}
		r.Close()
		for _, v := range []int{3, 4, 5} {
			n, ok := r.Read()
			check.True(t, ok && v == n, "应读到最近三项")
		}
		_, ok := r.Read()
		check.True(t, !ok, "读完应结束")
	})
}

func TestWaitOnEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRing(1)
		ch := check.Async(func() int {
			v, _ := r.Read()
			return v
		})
		check.Pending(t, ch)
		r.Write(9)
		check.Equal(t, <-ch, 9)
		r.Close()
	})
}
