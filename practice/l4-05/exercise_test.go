package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLastSignal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		check.True(t, Any() == nil, "空集合约定返回 nil")
		var ins []<-chan struct{}
		last := make(chan struct{})
		for range 9 {
			ins = append(ins, make(chan struct{}))
		}
		out := Any(append(ins, last)...)
		check.Pending(t, out)
		close(last)
		_, ok := <-out
		check.True(t, !ok, "输出应关闭")
	})
}
