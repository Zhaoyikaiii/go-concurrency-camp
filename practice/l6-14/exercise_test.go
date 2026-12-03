package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFIFOAndSleep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := NewShop(2)
		customer := check.Async(func() int {
			n, _ := s.Next()
			return n
		})
		check.Pending(t, customer)
		check.True(t, s.Enter(7), "应唤醒理发师")
		check.Equal(t, <-customer, 7)
		check.True(t, s.Enter(2) && s.Enter(3) && !s.Enter(4), "容量不正确")
		s.Close()
		for _, id := range []int{2, 3} {
			v, ok := s.Next()
			check.True(t, ok && v == id, "顺序错误")
		}
		_, ok := s.Next()
		check.True(t, !ok, "关闭后应结束")
	})
}
