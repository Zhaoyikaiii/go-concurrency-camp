package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestDirections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var relay func(<-chan string, chan<- string) = Relay
		out := make(chan string)
		go relay(check.Stream("a", "b", "a"), out)
		check.Equal(t, check.Collect(out), []string{"a", "b", "a"})
	})
}
