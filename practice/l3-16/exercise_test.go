package exercise

import (
	"strings"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestAllRoles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var log check.Log[string]
		FizzBuzz(16, log.Add)
		check.Equal(t, strings.Join(log.Values(), " "), "1 2 fizz 4 buzz fizz 7 8 fizz buzz 11 fizz 13 14 fizzbuzz 16")
	})
}
