package exercise

import (
	"context"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCountsAndClosesBodies(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		docs := map[string]string{"a": "", "b": "one\ntwo\n", "c": "last"}
		var closed atomic.Int32
		n, err := TotalLines(context.Background(), []string{"a", "b", "c"}, func(_ context.Context, p string) (io.ReadCloser, error) {
			return check.ReadCloser{Reader: strings.NewReader(docs[p]), OnClose: func() error {
				closed.Add(1)
				return nil
			}}, nil
		})
		check.Equal(t, err, nil)
		check.Equal(t, n, 3)
		check.Equal(t, closed.Load(), int32(3))
	})
}

func TestReadFailureClosesBody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var closed atomic.Int32
		_, err := TotalLines(context.Background(), []string{"broken"}, func(context.Context, string) (io.ReadCloser, error) {
			return check.ReadCloser{Reader: check.ErrorReader{}, OnClose: func() error {
				closed.Add(1)
				return nil
			}}, nil
		})
		check.True(t, err != nil, "应返回文档读取错误")
		check.Equal(t, closed.Load(), int32(1))
	})
}
