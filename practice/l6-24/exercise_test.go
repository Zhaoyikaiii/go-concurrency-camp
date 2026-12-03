package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestThresholds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var p Party
		check.True(t, p.TryDean() && !p.TryStudent() && p.DeanOut(), "空房巡查")
		for range 50 {
			check.True(t, p.TryStudent(), "学生应能入场")
		}
		check.True(t, !p.TryDean(), "50 尚未超过阈值")
		p.TryStudent()
		check.True(t, p.TryDean() && !p.TryStudent() && !p.DeanOut(), "清场期间的约束错误")
		for range 51 {
			p.StudentOut()
		}
		check.True(t, p.DeanOut() && p.TryStudent(), "房间应重新开放")
	})
}
