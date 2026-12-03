package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestLostWorkerAndLateCompletion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		c := NewCoordinator(2, time.Second)
		a, ok := c.Assign(now)
		check.True(t, ok, "应发放任务")
		b, ok := c.Assign(now)
		check.True(t, ok && a.Task != b.Task, "重复发放")
		_, ok = c.Assign(now)
		check.True(t, !ok, "有效租约内重复派发")
		check.True(t, c.Finish(b), "完成第二个任务失败")
		retry, ok := c.Assign(now.Add(time.Second))
		check.True(t, ok && retry.Task == a.Task && retry.Attempt != a.Attempt, "超时任务需要新尝试编号")
		check.True(t, !c.Finish(a) && c.Finish(retry) && !c.Finish(retry), "旧完成或重复完成不应生效")
		_, ok = c.Assign(now.Add(time.Hour))
		check.True(t, !ok, "已完成任务被重新派发")
	})
}
