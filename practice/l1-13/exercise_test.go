package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFullEmptyAndZero(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int, 1)
		check.True(t, TrySend(ch, 0), "有空位应写入")
		check.True(t, !TrySend(ch, 7), "满时不能覆盖")
		v, ok := TryReceive(ch)
		check.True(t, v == 0 && ok, "0 是一条有效消息")
		_, ok = TryReceive(ch)
		check.True(t, !ok, "空时应立即返回")
		close(ch)
		_, ok = TryReceive(ch)
		check.True(t, !ok, "关闭后没有业务值")
	})
}
