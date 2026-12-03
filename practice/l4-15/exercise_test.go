package exercise

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestTwoOutcomes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		check.True(t, WaitFor(&wg, time.Hour), "空组应立即完成")
		wg.Add(1)
		check.True(t, !WaitFor(&wg, time.Second), "未完成应超时")
		wg.Done()
		synctest.Wait()
		check.True(t, WaitFor(&wg, time.Hour), "任务最终应完成")
	})
}
