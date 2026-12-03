package exercise

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestLocalLinksAndCycles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pages := map[string][]string{"http://a.test/": {"http://a.test/post", "http://b.test/", "http://a.test/post"}, "http://a.test/post": {"http://a.test/"}}
		var mu sync.Mutex
		calls := map[string]int{}
		got, err := Mirror(context.Background(), "http://a.test/", func(_ context.Context, u string) ([]string, error) {
			mu.Lock()
			defer mu.Unlock()
			calls[u]++
			v, ok := pages[u]
			if !ok {
				return nil, errors.New("external fetch")
			}
			return v, nil
		})
		check.Equal(t, err, nil)
		check.Equal(t, calls, map[string]int{"http://a.test/": 1, "http://a.test/post": 1})
		check.Equal(t, got, map[string][]string{"/": {"/post", "/post"}, "/post": {"/"}})
	})
}

func TestCancelFetch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		entered := make(chan struct{})
		done := check.Async(func() error {
			_, err := Mirror(ctx, "http://a.test/", func(c context.Context, _ string) ([]string, error) {
				close(entered)
				<-c.Done()
				return nil, c.Err()
			})
			return err
		})
		<-entered
		cancel()
		check.True(t, errors.Is(<-done, context.Canceled), "在途抓取没有传播取消")
	})
}
