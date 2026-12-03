package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSlowSubscriberAndUnsubscribe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var b Broker
		slow, stopSlow := b.Subscribe(1)
		fast, stopFast := b.Subscribe(2)
		b.Publish("one")
		check.Equal(t, <-fast, "one")
		b.Publish("two")
		check.Equal(t, <-fast, "two")
		stopSlow()
		check.Equal(t, check.Collect(slow), []string{"one"})
		check.Parallel(12, func(i int) {
			ch, stop := b.Subscribe(1)
			b.Publish("tick")
			stop()
			_ = check.Collect(ch)
		})
		stopFast()
		for range fast {
		}
	})
}
