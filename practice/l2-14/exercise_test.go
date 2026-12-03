package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestDrainAndWake(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue()
		check.True(t, q.Push(0) && q.Push(7), "开放队列可写")
		q.Close()
		q.Close()
		for _, v := range []int{0, 7} {
			got, ok := q.Pop()
			check.True(t, ok && got == v, "应按 FIFO 排空")
		}
		_, ok := q.Pop()
		check.True(t, !ok && !q.Push(9), "关闭后应报告结束")
	})
}

func TestWakeEveryReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := NewQueue()
		pop := func() bool {
			_, ok := q.Pop()
			return ok
		}
		a, b := check.Async(pop), check.Async(pop)
		check.Pending(t, a)
		q.Close()
		check.True(t, !<-a && !<-b, "所有读者应醒来")
	})
}
