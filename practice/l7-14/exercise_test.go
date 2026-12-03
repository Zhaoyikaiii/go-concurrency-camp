package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestEvictionAndUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache(2)
		c.Put("a", 1)
		c.Put("b", 2)
		v, ok := c.Get("a")
		check.True(t, ok, "a 应命中")
		check.Equal(t, v, 1)
		c.Put("c", 3)
		_, ok = c.Get("b")
		check.True(t, !ok, "应淘汰 b")
		c.Put("a", 9)
		c.Put("d", 4)
		_, ok = c.Get("c")
		check.True(t, !ok, "更新 a 应提升其顺序")
		check.Parallel(20, func(i int) {
			c.Put("a", 9)
			c.Get("d")
		})
		v, ok = c.Get("a")
		check.True(t, ok, "a 应保留")
		check.Equal(t, v, 9)
	})
}
