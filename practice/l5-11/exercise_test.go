package exercise

import (
	"testing"
	"testing/synctest"
	"time"

	"concurrency.camp/practice/internal/check"
)

func TestHappensBeforeRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var shared int
		Publish(func() {
			time.Sleep(time.Second)
			shared = 42
		}, func() { check.Equal(t, shared, 42) })
		check.Equal(t, shared, 42)
	})
}
