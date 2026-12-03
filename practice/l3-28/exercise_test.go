package exercise

import (
	"io"
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFirstLines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := []io.Reader{strings.NewReader("a\nd\n"), strings.NewReader("a\nb\nz\n"), strings.NewReader("")}
		v, err := SortedHead(in, 4)
		check.Equal(t, err, nil)
		check.Equal(t, v, []string{"a", "a", "b", "d"})
		v, err = SortedHead(nil, 3)
		check.Equal(t, len(v), 0)
		check.Equal(t, err, nil)
	})
}

func TestReadFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, err := SortedHead([]io.Reader{check.ErrorReader{}}, 2)
		check.True(t, err != nil, "读取失败应报告")
	})
}
