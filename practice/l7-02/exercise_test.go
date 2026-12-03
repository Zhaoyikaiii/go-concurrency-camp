package exercise

import (
	"testing"
	"testing/fstest"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestIndependentWorkingDirectories(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tree := fstest.MapFS{"a/x": {Data: []byte("left")}, "b/x": {Data: []byte("right")}}
		a, b := NewSession(tree), NewSession(tree)
		check.Equal(t, a.CD("a"), nil)
		check.Equal(t, b.CD("b"), nil)
		got := make([]string, 2)
		check.Parallel(2, func(i int) {
			data, err := []*Session{a, b}[i].Get("x")
			if err == nil {
				got[i] = string(data)
			}
		})
		check.Equal(t, got, []string{"left", "right"})
		check.True(t, a.CD("missing") != nil, "不存在的目录应报错")
		a.Close()
		_, err := a.Get("x")
		check.True(t, err != nil, "已关闭会话仍可读取")
		data, err := b.Get("x")
		check.Equal(t, err, nil)
		check.Equal(t, string(data), "right")
		b.Close()
	})
}
