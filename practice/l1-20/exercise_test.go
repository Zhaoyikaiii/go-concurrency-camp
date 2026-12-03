package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestAcknowledgeAfterWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		hold := make(chan struct{})
		var log check.Log[string]
		go StopAfter(check.Stream("one", "STOP", "later"), func(s string) {
			log.Add(s)
			if s == "STOP" {
				<-hold
			}
		}, done)
		check.Pending(t, done)
		close(hold)
		<-done
		check.Equal(t, log.Values(), []string{"one", "STOP"})
	})
}
