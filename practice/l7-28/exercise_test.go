package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestStaleControllerAndDuplicateInstall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s Shard
		first := map[string]string{"x": "old"}
		check.True(t, s.Install(1, first), "首次安装失败")
		first["x"] = "leaked"
		v, ok := s.Get("x")
		check.True(t, ok, "数据丢失")
		check.Equal(t, v, "old")
		check.True(t, s.Install(2, map[string]string{"x": "new"}), "新配置未生效")
		check.True(t, !s.Put(1, "x", "stale"), "拒绝旧 epoch 写")
		check.True(t, s.Put(2, "x", "live"), "新 epoch 写失败")
		check.Parallel(10, func(i int) {
			s.Install(2, map[string]string{"x": "retry"})
			s.Install(1, first)
		})
		v, _ = s.Get("x")
		check.Equal(t, v, "live")
		check.True(t, !s.Install(1, first), "旧配置安装应失败")
	})
}
