package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestNonblockingProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		check.True(t, g.TryWait(), "初始应清零")
		g.Add(2)
		wait := check.Run(g.Wait)
		g.Done()
		check.True(t, !g.TryWait(), "还剩一项")
		check.Pending(t, wait)
		g.Done()
		<-wait
		check.True(t, g.TryWait(), "最后一项已完成")
	})
}
