package exercise

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestWaitReuseAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := NewPool(1)
		id, err := p.Borrow(context.Background())
		check.Equal(t, err, nil)
		ctx, cancel := context.WithCancel(context.Background())
		waiting := check.Async(func() error {
			_, e := p.Borrow(ctx)
			return e
		})
		check.Pending(t, waiting)
		cancel()
		check.True(t, errors.Is(<-waiting, context.Canceled), "借用应可取消")
		next := check.Async(func() int {
			v, e := p.Borrow(context.Background())
			if e != nil {
				return -1
			}
			return v
		})
		check.Pending(t, next)
		p.Release(id)
		check.Equal(t, <-next, id)
		closed := check.Async(func() error {
			_, e := p.Borrow(context.Background())
			return e
		})
		check.Pending(t, closed)
		p.Close()
		check.True(t, <-closed != nil, "关闭后等待者应返回错误")
		p.Release(id)
		_, err = p.Borrow(context.Background())
		check.True(t, err != nil, "关闭后不可再借")
	})
}
