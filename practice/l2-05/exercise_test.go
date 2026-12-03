package exercise

import (
	"strconv"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSharedReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Cache
		_, ok := c.Get("x")
		check.True(t, !ok, "空缓存应未命中")
		check.Parallel(80, func(i int) {
			key := strconv.Itoa(i)
			c.Set(key, "v")
			_, _ = c.Get(key)
		})
		for i := range 80 {
			v, ok := c.Get(strconv.Itoa(i))
			check.True(t, ok && v == "v", "键值未保留")
		}
	})
}
