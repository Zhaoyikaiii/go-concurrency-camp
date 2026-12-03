package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPhases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCeremony()
		check.True(t, c.Enter(1) && c.Enter(2) && c.CheckIn(1) && c.JudgeIn(), "入场登记")
		check.True(t, !c.Enter(3) && !c.Confirm() && !c.Leave(1), "不能跳过登记或离场")
		check.True(t, c.CheckIn(2) && c.Confirm() && !c.Leave(2), "法官在场不能离开")
		c.JudgeOut()
		check.True(t, c.Leave(1) && c.Leave(2) && c.Enter(3), "本轮结束应开放")
	})
}
