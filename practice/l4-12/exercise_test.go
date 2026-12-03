package exercise

import (
	"context"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestCancelLoser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := make(chan struct{})
		quit := make(chan struct{})
		v, e := Fastest(context.Background(), func(c context.Context) string {
			close(start)
			<-c.Done()
			close(quit)
			return "slow"
		}, func(context.Context) string {
			<-start
			return "fast"
		})
		check.Equal(t, e, nil)
		check.Equal(t, v, "fast")
		<-quit
		_, e = Fastest(context.Background())
		check.True(t, e != nil, "空列表应报告错误")
	})
}
