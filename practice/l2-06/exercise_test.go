package exercise

import (
	"strconv"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndependentKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var r Registry
		check.Parallel(50, func(i int) { r.Put(strconv.Itoa(i), i) })
		v, ok := r.Get("0")
		check.True(t, ok && v == 0, "0 应是有效值")
		r.Put("0", 12)
		v, _ = r.Get("0")
		check.Equal(t, v, 12)
		r.Delete("0")
		_, ok = r.Get("0")
		check.True(t, !ok, "删除后应未命中")
	})
}
