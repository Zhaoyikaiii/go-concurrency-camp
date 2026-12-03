package exercise

import (
	"sync/atomic"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestPublishedAfterReturn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var o Once
		begun, release := make(chan struct{}), make(chan struct{})
		var initialized atomic.Bool
		a := check.Run(func() {
			o.Do(func() {
				close(begun)
				<-release
				initialized.Store(true)
			})
		})
		<-begun
		attempt := make(chan struct{})
		b := check.Async(func() bool {
			close(attempt)
			o.Do(func() { t.Error("初始化执行两次") })
			return initialized.Load()
		})
		<-attempt
		close(release)
		<-a
		check.True(t, <-b, "Do 在初始化完成以前就返回了")
	})
}
