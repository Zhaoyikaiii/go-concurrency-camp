package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestFollowersWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := NewOnce()
		entered, hold := make(chan struct{}), make(chan struct{})
		a := check.Run(func() {
			o.Do(func() {
				close(entered)
				<-hold
			})
		})
		<-entered
		b := check.Run(func() { o.Do(func() { t.Error("回调重复执行") }) })
		check.Pending(t, b)
		close(hold)
		<-a
		<-b
	})
}
