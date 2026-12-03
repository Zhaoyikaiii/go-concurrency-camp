package exercise

import (
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestJoinedCallsAndIndependentKeys(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g Group
		var count atomic.Int32
		entered := make(chan struct{}, 4)
		release := make(chan struct{})
		work := func() (int, error) {
			count.Add(1)
			entered <- struct{}{}
			<-release
			return 7, nil
		}
		call := func(key string) int {
			v, err := g.Do(key, work)
			if err != nil {
				return -1
			}
			return v
		}
		a := check.Async(func() int { return call("a") })
		<-entered
		b := check.Async(func() int { return call("a") })
		c := check.Async(func() int { return call("c") })
		<-entered
		synctest.Wait()
		before := count.Load()
		close(release)
		check.Equal(t, []int{<-a, <-b, <-c}, []int{7, 7, 7})
		check.Equal(t, before, int32(2))
		bad := errors.New("retry")
		_, err := g.Do("a", func() (int, error) { return 0, bad })
		check.True(t, errors.Is(err, bad), "错误被旧缓存遮盖")
		v, err := g.Do("a", func() (int, error) { return 13, nil })
		check.Equal(t, err, nil)
		check.Equal(t, v, 13)
	})
}
