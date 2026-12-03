package exercise

import (
	"context"
	"crypto/md5"
	"errors"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBoundedAndCorrect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started := make(chan struct{}, 3)
		release := make(chan struct{})
		var got map[string][md5.Size]byte
		var err error
		done := check.Run(func() {
			got, err = Digests(context.Background(), []string{"a", "b", "c"}, 2, func(_ context.Context, p string) ([]byte, error) {
				started <- struct{}{}
				<-release
				return []byte(p), nil
			})
		})
		synctest.Wait()
		n := len(started)
		close(release)
		<-done
		check.Equal(t, n, 2)
		check.Equal(t, err, nil)
		check.Equal(t, got, map[string][md5.Size]byte{"a": md5.Sum([]byte("a")), "b": md5.Sum([]byte("b")), "c": md5.Sum([]byte("c"))})
	})
}

func TestEmptyAndReadError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		empty, err := Digests(context.Background(), nil, 1, func(context.Context, string) ([]byte, error) { panic("unexpected read") })
		check.Equal(t, len(empty), 0)
		check.Equal(t, err, nil)
		bad := errors.New("unreadable")
		_, err = Digests(context.Background(), []string{"bad"}, 1, func(context.Context, string) ([]byte, error) { return nil, bad })
		check.True(t, errors.Is(err, bad), "应保留读取错误")
	})
}
