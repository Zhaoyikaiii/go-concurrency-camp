package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestBroadcast(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewConfig()
		var answers []<-chan string
		for range 3 {
			answers = append(answers, check.Async(c.Wait))
		}
		for _, ch := range answers {
			check.Pending(t, ch)
		}
		c.Publish("v2")
		for _, ch := range answers {
			check.Equal(t, <-ch, "v2")
		}
		check.Equal(t, c.Wait(), "v2")
	})
}
